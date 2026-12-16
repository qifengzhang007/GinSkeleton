package redis_factory

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ginskeleton/app/core/event_manage"
	"ginskeleton/app/global/my_errors"
	"ginskeleton/app/global/variable"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// 本封装基于 github.com/redis/go-redis/v9 ，通过 UniversalClient 统一支持三种模式：
// direct(直连单库)、sentinel(哨兵)、cluster(集群)
var (
	universalClient redis.UniversalClient
	onceInit        sync.Once
	connVerified    atomic.Bool
)

// redisLogger 实现 go-redis v9 内部 Logging 接口，将日志统一转发到项目 zap 日志体系
type redisLogger struct{}

func (redisLogger) Printf(_ context.Context, format string, v ...interface{}) {
	if variable.ZapLog != nil {
		variable.ZapLog.Warn(fmt.Sprintf(format, v...))
	}
}

// 本包处于程序底层，包级 init 执行时 bootstrap 尚未将 config/config.yml 初始化为全局变量(variable.ConfigYml)，
// 因此采用懒加载模式：首次调用 GetOneRedisClient 时才初始化客户端
func lazyInitRedisClient() {
	onceInit.Do(func() {
		universalClient = initRedisClient()
	})
}

func initRedisClient() redis.UniversalClient {
	if variable.ConfigYml == nil {
		log.Fatal(my_errors.ErrorsConfigInitFail + "variable.ConfigYml 未初始化，请检查 bootstrap 初始化流程")
	}
	opts := &redis.UniversalOptions{
		Password:        variable.ConfigYml.GetString("Redis.Auth"),
		PoolSize:        variable.ConfigYml.GetInt("Redis.PoolSize"),
		MinIdleConns:    variable.ConfigYml.GetInt("Redis.MinIdleConns"),
		ConnMaxIdleTime: time.Duration(variable.ConfigYml.GetInt("Redis.ConnMaxIdleTime")) * time.Second,
		DialTimeout:     time.Duration(variable.ConfigYml.GetInt("Redis.DialTimeout")) * time.Second,
		ReadTimeout:     time.Duration(variable.ConfigYml.GetInt("Redis.ReadTimeout")) * time.Second,
		WriteTimeout:    time.Duration(variable.ConfigYml.GetInt("Redis.WriteTimeout")) * time.Second,
	}

	switch mode := strings.ToLower(variable.ConfigYml.GetString("Redis.Mode")); mode {
	case "direct", "":
		// 直连单库模式
		opts.Addrs = []string{variable.ConfigYml.GetString("Redis.Direct.Host") + ":" +
			strconv.Itoa(variable.ConfigYml.GetInt("Redis.Direct.Port"))}
		opts.DB = variable.ConfigYml.GetInt("Redis.IndexDb")
	case "sentinel":
		// 哨兵模式：设置 MasterName 后，UniversalClient 自动创建 FailoverClient，
		// 主节点发生切换(failover)时客户端会自动感知并连接到新的主节点
		opts.Addrs = variable.ConfigYml.GetStringSlice("Redis.Sentinel.Addrs")
		opts.MasterName = variable.ConfigYml.GetString("Redis.Sentinel.MasterName")
		opts.SentinelPassword = variable.ConfigYml.GetString("Redis.Sentinel.SentinelAuth")
		opts.DB = variable.ConfigYml.GetInt("Redis.IndexDb")
	case "cluster":
		// 集群模式：redis cluster 官方设计仅支持 0 号数据库(SELECT 命令在集群模式被禁用)，此处强制使用 0 号库，忽略 IndexDb 配置
		opts.Addrs = variable.ConfigYml.GetStringSlice("Redis.Cluster.Addrs")
		if indexDb := variable.ConfigYml.GetInt("Redis.IndexDb"); indexDb != 0 {
			log.Printf("配置警告：config/config.yml 配置项 Redis.IndexDb=%d 在集群模式下无效，已强制设置为 0 号数据库\n", indexDb)
		}
		opts.DB = 0
	default:
		log.Fatal(my_errors.ErrorsConfigInitFail + "config/config.yml 配置项 Redis.Mode 值非法：" + mode + "，可选值：direct、sentinel、cluster")
	}

	// go-redis 内部日志（如哨兵模式的 sentinel: new master 等）统一转发到本项目 zap 日志体系记录
	redis.SetLogger(redisLogger{})

	client := redis.NewUniversalClient(opts)

	// 将redis的关闭事件，注册在全局事件统一管理器，由程序退出时统一销毁
	eventManageFactory := event_manage.CreateEventManageFactory()
	if _, exists := eventManageFactory.Get(variable.EventDestroyPrefix + "Redis"); exists == false {
		eventManageFactory.Set(variable.EventDestroyPrefix+"Redis", func(args ...interface{}) {
			_ = client.Close()
		})
	}
	return client
}

// 从连接池获取一个redis连接（go-redis 内部自动管理连接池，此处返回的是对统一客户端的封装）
func GetOneRedisClient() *RedisClient {
	lazyInitRedisClient()
	// 仅在连接尚未验证通过时执行 ping 检测并支持短暂重试；
	// 验证通过后由 go-redis 连接池自动维护连接与重连（服务端重启、网络切换等场景），无需每次获取都 Ping
	if !connVerified.Load() {
		maxRetryTimes := variable.ConfigYml.GetInt("Redis.ConnFailRetryTimes")
		if maxRetryTimes < 1 {
			maxRetryTimes = 1
		}
		for i := 1; i <= maxRetryTimes; i++ {
			// 通过执行 ping 命令检测连接是否有效
			// 连接不可用可能会发生的场景主要有：服务端redis重启、客户端网络在有线和无线之间切换等
			if err := universalClient.Ping(context.Background()).Err(); err != nil {
				if i == maxRetryTimes {
					variable.ZapLog.Error(my_errors.ErrorsRedisGetConnFail, zap.Error(err))
					return nil
				}
				//如果出现网络短暂的抖动，短暂休眠后，支持自动重连
				time.Sleep(time.Second * time.Duration(variable.ConfigYml.GetInt("Redis.ReConnectInterval")))
			} else {
				connVerified.Store(true)
				break
			}
		}
	}
	return &RedisClient{client: universalClient}
}

// 定义一个redis客户端结构体
type RedisClient struct {
	client redis.UniversalClient
}

// 为 go-redis 客户端封装统一操作函数入口
func (r *RedisClient) Execute(cmd string, args ...interface{}) (interface{}, error) {
	return r.client.Do(context.Background(), append([]interface{}{cmd}, args...)...).Result()
}

// 释放连接到连接池
// go-redis 的 UniversalClient 内部自动管理连接池，无需手动释放，保留该函数仅为兼容旧版调用代码
func (r *RedisClient) ReleaseOneRedisClient() {
}

// GetUniversalClient 获取底层的 go-redis 统一客户端，用于使用 go-redis 提供的强类型命令（如 Set/Get/ZAdd 等）
func (r *RedisClient) GetUniversalClient() redis.UniversalClient {
	return r.client
}

//  封装几个数据类型转换的函数（go-redis 的 Do 命令返回结果中：字符串为 string、整数为 int64、切片为 []interface{}）

// bool 类型转换
func (r *RedisClient) Bool(reply interface{}, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	switch v := reply.(type) {
	case int64:
		return v != 0, nil
	case string:
		return v == "1" || strings.EqualFold(v, "ok") || strings.EqualFold(v, "true"), nil
	case []byte:
		return r.Bool(string(v), nil)
	case bool:
		return v, nil
	}
	return false, fmt.Errorf("redis_factory: 无法将类型 %T 转换为 bool", reply)
}

// string 类型转换
func (r *RedisClient) String(reply interface{}, err error) (string, error) {
	if err != nil {
		return "", err
	}
	switch v := reply.(type) {
	case string:
		return v, nil
	case []byte:
		return string(v), nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case nil:
		return "", redis.Nil
	}
	return "", fmt.Errorf("redis_factory: 无法将类型 %T 转换为 string", reply)
}

// strings 类型转换
func (r *RedisClient) Strings(reply interface{}, err error) ([]string, error) {
	if err != nil {
		return nil, err
	}
	switch v := reply.(type) {
	case []interface{}:
		strSlice := make([]string, 0, len(v))
		for _, item := range v {
			str, itemErr := r.String(item, nil)
			if itemErr != nil {
				return nil, itemErr
			}
			strSlice = append(strSlice, str)
		}
		return strSlice, nil
	case []string:
		return v, nil
	case nil:
		return nil, redis.Nil
	}
	return nil, fmt.Errorf("redis_factory: 无法将类型 %T 转换为 []string", reply)
}

// Float64 类型转换
func (r *RedisClient) Float64(reply interface{}, err error) (float64, error) {
	if err != nil {
		return 0, err
	}
	switch v := reply.(type) {
	case string:
		return strconv.ParseFloat(v, 64)
	case []byte:
		return strconv.ParseFloat(string(v), 64)
	case int64:
		return float64(v), nil
	case float64:
		return v, nil
	case nil:
		return 0, redis.Nil
	}
	return 0, fmt.Errorf("redis_factory: 无法将类型 %T 转换为 float64", reply)
}

// int 类型转换
func (r *RedisClient) Int(reply interface{}, err error) (int, error) {
	res, err := r.Int64(reply, err)
	return int(res), err
}

// int64 类型转换
func (r *RedisClient) Int64(reply interface{}, err error) (int64, error) {
	if err != nil {
		return 0, err
	}
	switch v := reply.(type) {
	case int64:
		return v, nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	case []byte:
		return strconv.ParseInt(string(v), 10, 64)
	case nil:
		return 0, redis.Nil
	}
	return 0, fmt.Errorf("redis_factory: 无法将类型 %T 转换为 int64", reply)
}

// uint64 类型转换
func (r *RedisClient) Uint64(reply interface{}, err error) (uint64, error) {
	if err != nil {
		return 0, err
	}
	switch v := reply.(type) {
	case int64:
		if v < 0 {
			return 0, fmt.Errorf("redis_factory: 无法将负数 %d 转换为 uint64", v)
		}
		return uint64(v), nil
	case string:
		return strconv.ParseUint(v, 10, 64)
	case []byte:
		return strconv.ParseUint(string(v), 10, 64)
	case nil:
		return 0, redis.Nil
	}
	return 0, fmt.Errorf("redis_factory: 无法将类型 %T 转换为 uint64", reply)
}

// Bytes 类型转换
func (r *RedisClient) Bytes(reply interface{}, err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}
	switch v := reply.(type) {
	case []byte:
		return v, nil
	case string:
		return []byte(v), nil
	case nil:
		return nil, redis.Nil
	}
	return nil, fmt.Errorf("redis_factory: 无法将类型 %T 转换为 []byte", reply)
}

// 判断错误是否为 redis 空值错误（key不存在），等价于 redigo 的 redis.ErrNil
func IsRedisNilErr(err error) bool {
	return errors.Is(err, redis.Nil)
}
