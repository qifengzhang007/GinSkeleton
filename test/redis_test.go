package test

import (
	"fmt"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/utils/redis_factory"
	_ "ginskeleton/bootstrap"
	"testing"
	"time"

	"go.uber.org/zap"
)

// 普通的key  value
func TestRedisKeyValue(t *testing.T) {
	// 从连接池获取一个连接
	redisClient := redis_factory.GetOneRedisClient()
	if redisClient == nil {
		t.Fatal("获取 redis 连接失败")
	}

	//  set 命令, 因为 set  key  value 在redis客户端执行以后返回的是 ok，所以取回结果就应该是 string 格式
	res, err := redisClient.String(redisClient.Execute("set", "key2020", "value202022"))
	if err != nil {
		t.Errorf("单元测试失败,%s\n", err.Error())
	} else {
		variable.ZapLog.Info("Info 日志", zap.String("key2020", res))
	}
	//  get 命令，分为两步：1.执行get命令 2.将结果转为需要的格式
	if res, err = redisClient.String(redisClient.Execute("get", "key2020")); err != nil {
		t.Errorf("单元测试失败,%s\n", err.Error())
	}
	variable.ZapLog.Info("get key2020 ", zap.String("key2020", res))

	// go-redis 内部自动管理连接池，无需手动释放，此行仅为兼容旧写法，可省略
	redisClient.ReleaseOneRedisClient()

}

// hash 键、值
func TestRedisHashKey(t *testing.T) {

	redisClient := redis_factory.GetOneRedisClient()
	if redisClient == nil {
		t.Fatal("获取 redis 连接失败")
	}

	//  hash键  set 命令, 因为 hSet h_key  key  value 在redis客户端执行以后返回的是 1 或者  0，所以按照int64格式取回
	res, err := redisClient.Int64(redisClient.Execute("hSet", "h_key2020", "hKey2020", "value2020_hash"))
	if err != nil {
		t.Errorf("单元测试失败,%s\n", err.Error())
	} else {
		fmt.Println(res)
	}
	//  hash键  get 命令，分为两步：1.执行get命令 2.将结果转为需要的格式
	res2, err := redisClient.String(redisClient.Execute("hGet", "h_key2020", "hKey2020"))
	if err != nil {
		t.Errorf("单元测试失败,%s\n", err.Error())
	}
	fmt.Println(res2)

	// go-redis 内部自动管理连接池，无需手动释放，此行仅为兼容旧写法，可省略
	redisClient.ReleaseOneRedisClient()
}

// 测试 redis 连接池
func TestRedisConnPool(t *testing.T) {

	for i := 1; i <= 20; i++ {
		go func() {
			redisClient := redis_factory.GetOneRedisClient()
			if redisClient == nil {
				fmt.Println("获取 redis 连接失败")
				return
			}
			fmt.Printf("获取的redis数据库连接池地址：%p\n", redisClient)
			time.Sleep(time.Second * 10)
			fmt.Printf("阻塞过程中，您可以通过redis命令  client  list   查看链接的客户端")
			// redisClient.ReleaseOneRedisClient() // 释放从连接池获取的连接，此行仅为兼容旧写法，可省略,最新版本已经更换了底层包，会自动管理连接池
		}()
	}
	time.Sleep(time.Second * 20)
}

// 测试redis 网络中断自动重连机制
func TestRedisReConn(t *testing.T) {
	redisClient := redis_factory.GetOneRedisClient()
	if redisClient == nil {
		t.Fatal("获取 redis 连接失败")
	}
	res, err := redisClient.String(redisClient.Execute("set", "key2020", "测试网络抖动，自动重连机制"))
	if err != nil {
		t.Errorf("单元测试失败,%s\n", err.Error())
	} else {
		variable.ZapLog.Info("Info 日志", zap.String("key2020", res))
	}

	// redisClient.ReleaseOneRedisClient() // 释放从连接池获取的连接，此行仅为兼容旧写法，可省略,最新版本已经更换了底层包，会自动管理连接池

	//  以上内容输出后 ， 拔掉网线, 模拟短暂的网络抖动
	t.Log("请在 10秒之内拔掉网线")
	time.Sleep(time.Second * 10)
	// 断网情况下就会自动进行重连（go-redis 内部自动重连机制）
	redisClient = redis_factory.GetOneRedisClient()
	if redisClient == nil {
		t.Fatal("获取 redis 连接失败")
	}
	if res, err = redisClient.String(redisClient.Execute("get", "key2020")); err != nil {
		t.Errorf("单元测试失败,%s\n", err.Error())
	} else {
		t.Log("获取的值：", res)
	}
	// redisClient.ReleaseOneRedisClient() // 释放从连接池获取的连接，此行仅为兼容旧写法，可省略,最新版本已经更换了底层包，会自动管理连接池
}

// 获取结果是切片的数据类型
func TestRedisResSlice(t *testing.T) {
	redisClient := redis_factory.GetOneRedisClient()
	if redisClient == nil {
		t.Fatal("获取 redis 连接失败")
	}
	res, err := redisClient.Int64(redisClient.Execute("zAdd", "users", 100, "张三丰", 90, "张翠山", 80, "张无忌"))
	if err != nil {
		t.Errorf("单元测试失败,%s\n", err.Error())
	} else {
		variable.ZapLog.Info("Info 日志", zap.Int64("添加成员个数", res))
	}

	// 获取结果
	// zRevRange  users 0 1 使用redis客户端执行以后返回结果：
	// 1) "张三丰"
	// 2) "张翠山"
	// 在 go 中我们按照切片获取结果即可
	strS, err := redisClient.Strings(redisClient.Execute("zRevRange", "users", 0, 1))
	if err != nil {
		t.Errorf("单元测试失败,%s\n", err.Error())
	}
	t.Log("按照分数从高到低取出2个值：", strS)

	// zRange  users 0 1 使用redis客户端执行以后返回结果:
	//1) "张无忌"
	//2) "张翠山"
	// 在 go 中我们按照切片获取结果即可
	strS, err = redisClient.Strings(redisClient.Execute("zRange", "users", 0, 1))
	if err != nil {
		t.Errorf("单元测试失败,%s\n", err.Error())
	}
	t.Log("按照分数从低到高取出2个值：", strS)

	// redisClient.ReleaseOneRedisClient() // 释放从连接池获取的连接，此行仅为兼容旧写法，可省略,最新版本已经更换了底层包，会自动管理连接池
}

//  其他请参照以上示例即可
