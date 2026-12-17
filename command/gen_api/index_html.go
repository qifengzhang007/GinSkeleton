package gen_api

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"ginskeleton/app/global/variable"
)

// writeIndexHtml 生成左右两列布局的文档首页：
// 左侧为默认全部展开的树形导航（路由组 → 接口），右侧为接口详情内容。
// 单文件自包含（无外部依赖），双击即可在浏览器打开。
func (g *Generator) writeIndexHtml() error {
	authNavItem := `
<a class="nav-link" onclick="showPanel('panel-auth'); setActive(this)">入口说明</a>`
	if g.entry != "grpc" {
		authNavItem = `
<a class="nav-link" onclick="showPanel('panel-auth'); setActive(this)">一、接口授权说明</a>`
	}
	var sb strings.Builder
	sb.WriteString(`<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + html.EscapeString(g.manifest.ProjectKey) + ` 接口文档</title>
<style>
* { box-sizing: border-box; margin: 0; padding: 0; }
body { font-family: "Microsoft YaHei", "PingFang SC", Consolas, sans-serif; font-size: 14px; color: #2c3e50; }
.layout { display: flex; height: 100vh; }
.sidebar { width: 320px; min-width: 320px; height: 100vh; overflow-y: auto; background: #fff; color: #334155; border-right: 1px solid #e2e8f0; padding: 16px 0; }
.sidebar h1 { font-size: 17px; color: #0f172a; padding: 0 18px 6px; }
.sidebar .meta { font-size: 12px; color: #64748b; padding: 0 18px 14px; line-height: 1.7; border-bottom: 1px solid #e2e8f0; margin-bottom: 10px; }
.group-head { display: flex; align-items: center; padding: 7px 18px; cursor: pointer; user-select: none; }
.group-head:hover { background: #f1f5f9; }
.group-head .caret { display: inline-block; width: 14px; transition: transform .15s; color: #94a3b8; font-size: 12px; }
.group-head.closed .caret { transform: rotate(-90deg); }
.group-head .g-num { color: #94a3b8; font-size: 12px; margin-right: 2px; }
.group-head .g-name { color: #0369a1; font-weight: 600; margin-right: 6px; }
.group-head .g-comment { font-size: 12px; color: #64748b; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.group-head .g-count { margin-left: auto; font-size: 11px; background: #f1f5f9; border-radius: 8px; padding: 1px 7px; color: #64748b; }
.group-apis { list-style: none; padding: 2px 0 6px; }
.group-apis.closed { display: none; }
.group-apis a { display: block; padding: 5px 18px 5px 34px; color: #334155; text-decoration: none; font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.group-apis a:hover { background: #f1f5f9; color: #0f172a; }
.intro-link { display: block; padding: 8px 18px; color: #0369a1; font-weight: 600; text-decoration: none; border-bottom: 1px solid #e2e8f0; margin-bottom: 6px; }
.intro-link:hover { background: #f1f5f9; }
.intro-box { background: #fff; border: 1px solid #e2e8f0; border-radius: 8px; padding: 20px 24px; margin-bottom: 24px; }
.intro-box h2 { font-size: 18px; margin-bottom: 12px; color: #0f172a; }
.intro-box h3 { font-size: 15px; margin: 14px 0 6px; color: #1e293b; }
.intro-box h4 { font-size: 14px; margin: 12px 0 4px; color: #1e293b; }
.intro-box h5 { font-size: 13px; margin: 10px 0 4px; color: #1e293b; }
.intro-box p { line-height: 1.9; margin: 6px 0; color: #334155; }
.intro-box ul, .intro-box ol { padding-left: 22px; line-height: 1.9; color: #334155; }
.intro-box li { margin: 2px 0; }
.intro-box blockquote { border-left: 3px solid #93c5fd; background: #eff6ff; color: #1e40af; padding: 8px 14px; border-radius: 0 6px 6px 0; margin: 8px 0; font-size: 13px; }
.intro-box table { border-collapse: collapse; width: 100%; margin: 10px 0; font-size: 13px; }
.intro-box th, .intro-box td { border: 1px solid #e2e8f0; padding: 6px 10px; text-align: left; word-break: break-all; }
.intro-box th { background: #f1f5f9; }
.intro-box code { background: #f1f5f9; border-radius: 3px; padding: 1px 6px; font-size: 12px; color: #be185d; }
.intro-box pre { background: #f5f7fa; color: #1f2937; border-radius: 6px; padding: 14px 16px; overflow-x: auto; font-size: 12px; line-height: 1.6; margin: 10px 0; }
.intro-box pre code { background: transparent; padding: 0; color: inherit; }
.intro-box hr { border: none; border-top: 1px solid #e2e8f0; margin: 14px 0; }
.intro-box a { color: #0369a1; }
.group-apis .m { display: inline-block; font-size: 10px; font-weight: 700; border-radius: 3px; padding: 0 5px; margin-right: 6px; vertical-align: 1px; }
.m-get { background: #064e3b; color: #6ee7b7; }
.m-post { background: #78350f; color: #fcd34d; }
.m-put { background: #1e3a8a; color: #93c5fd; }
.m-del { background: #7f1d1d; color: #fca5a5; }
.m-grpc { background: #3b0764; color: #d8b4fe; }
.content { flex: 1; height: 100vh; overflow-y: auto; padding: 28px 40px 60px; background: #f8fafc; }
.content-inner { max-width: 980px; margin: 0 auto; }
.doc-title { font-size: 24px; margin-bottom: 6px; }
.doc-desc { color: #64748b; margin-bottom: 4px; }
.doc-meta { color: #94a3b8; font-size: 12px; margin-bottom: 24px; }
.auth-box { background: #fff; border: 1px solid #e2e8f0; border-radius: 8px; padding: 20px 24px; margin-bottom: 28px; }
.auth-box h2 { font-size: 17px; margin-bottom: 12px; color: #0f172a; }
.auth-box ol { padding-left: 20px; line-height: 2; }
.auth-box code { background: #f1f5f9; border-radius: 3px; padding: 1px 6px; font-size: 13px; color: #be185d; }
.pending-box { background: #fffbeb; border: 1px solid #fde68a; border-radius: 8px; padding: 20px 24px; margin-top: 28px; }
.pending-box h2 { font-size: 16px; color: #92400e; margin-bottom: 12px; }
section.group { background: #fff; border: 1px solid #e2e8f0; border-radius: 8px; padding: 22px 26px; margin-bottom: 24px; }
section.group > h2 { font-size: 18px; padding-bottom: 10px; border-bottom: 2px solid #e2e8f0; margin-bottom: 8px; }
.api-block { padding: 18px 0; border-bottom: 1px dashed #e2e8f0; }
.api-block:last-child { border-bottom: none; }
.api-block h3 { font-size: 15px; margin-bottom: 8px; }
.api-block h3 .tag { font-size: 10px; font-weight: 700; border-radius: 3px; padding: 1px 6px; margin-right: 8px; vertical-align: 1px; }
.api-line { color: #64748b; font-size: 13px; line-height: 1.9; }
.api-line code { background: #f1f5f9; border-radius: 3px; padding: 1px 6px; font-size: 12px; }
.api-block pre { background: #f5f7fa; color: #1f2937; border-radius: 6px; padding: 14px 16px; overflow-x: auto; font-size: 12px; line-height: 1.6; margin: 10px 0; }
.api-block table { border-collapse: collapse; width: 100%; margin: 8px 0; font-size: 13px; }
.api-block th, .api-block td { border: 1px solid #e2e8f0; padding: 6px 10px; text-align: left; word-break: break-all; }
.api-block th { background: #f1f5f9; }
.api-block .src { color: #059669; font-size: 12px; }
.api-block .src.warn { color: #d97706; }
.resizer { width: 6px; min-width: 6px; height: 100vh; cursor: col-resize; background: #e2e8f0; }
.resizer:hover, .resizer.dragging { background: #94a3b8; }
body.resizing { user-select: none; cursor: col-resize; }
.panel { display: none; }
.panel.active { display: block; }
.nav-link { display: block; padding: 8px 18px; color: #0369a1; font-weight: 600; text-decoration: none; border-bottom: 1px solid #e2e8f0; }
.nav-link:hover { background: #f1f5f9; }
.intro-link.active, .nav-link.active, .group-apis a.active { background: #eff6ff; color: #0369a1; }
.search-box { display: flex; margin: 0 14px 10px; border: 1px solid #e2e8f0; border-radius: 6px; overflow: hidden; background: #f8fafc; }
.search-box input { flex: 1; border: none; outline: none; padding: 6px 10px; font-size: 13px; background: transparent; color: #0f172a; }
.search-box button { border: none; cursor: pointer; padding: 0 10px; background: #e2e8f0; color: #475569; font-size: 14px; }
.search-box button:hover { background: #cbd5e1; }
.search-empty { padding: 10px 18px; color: #94a3b8; font-size: 12px; display: none; }
</style>
</head>
<body>
<div class="layout">
`)

	// ---------- 左侧树形导航（默认全部展开） ----------
	sb.WriteString(`<aside class="sidebar">
<h1>` + html.EscapeString(g.manifest.ProjectKey) + `</h1>
<div class="meta">MCP：` + html.EscapeString(g.manifest.McpName) + `<br>生成时间：` + html.EscapeString(g.manifest.GeneratedAt) + `<br>共 ` + strconv.Itoa(len(g.manifest.Groups)) + ` 个路由组</div>
<div class="search-box">
<input type="text" id="search-input" placeholder="搜索路由组 / 接口地址" onkeydown="if(event.key==='Enter'){searchMenu()}">
<button onclick="searchMenu()" title="搜索">&#128269;</button>
</div>
<div class="search-empty" id="search-empty">未找到匹配的路由组或接口</div>
<a class="intro-link active" onclick="openIntro(this)">0. 项目介绍</a>` + authNavItem + `
<nav>`)
	for i, grp := range g.manifest.Groups {
		num := strconv.Itoa(i + 1)
		sb.WriteString(`<div class="group">`)
		sb.WriteString(`<div class="group-head closed" onclick="openGroup(this, 'group-` + grp.Name + `')"><span class="caret">▼</span><span class="g-num">` + num + `.</span><span class="g-name">` + html.EscapeString(grp.Name) + `</span><span class="g-comment">` + html.EscapeString(grp.Comment) + `</span><span class="g-count">` + strconv.Itoa(grp.ApiCount) + `</span></div>`)
		sb.WriteString(`<ul class="group-apis closed">`)
		for _, api := range grp.Apis {
			sb.WriteString(`<li><a onclick="openApi(this, 'group-` + grp.Name + `', '` + api.Anchor + `')" title="` + html.EscapeString(api.Method+" "+api.Path+" "+api.Title) + `"><span class="m m-` + strings.ToLower(apiMethodClass(api.Method)) + `">` + api.Method + `</span>` + html.EscapeString(api.Path) + `</a></li>`)
		}
		sb.WriteString(`</ul></div>`)
	}
	sb.WriteString(`<a class="nav-link" onclick="showPanel('panel-pending'); setActive(this)">待补充清单</a>
</nav>
</aside>
<div class="resizer" id="resizer" title="拖动调整宽度"></div>`)

	// ---------- 右侧内容 ----------
	sb.WriteString(`<main class="content"><div class="content-inner">`)
	sb.WriteString(`<div class="doc-title">` + html.EscapeString(g.manifest.ProjectKey) + ` 接口文档（` + g.entry + ` 入口）</div>`)
	if g.manifest.Description != "" {
		sb.WriteString(`<div class="doc-desc">` + html.EscapeString(g.manifest.Description) + `</div>`)
	}
	sb.WriteString(`<div class="doc-meta">MCP 名称：` + html.EscapeString(g.manifest.McpName) + ` ｜ 数据生成时间：` + html.EscapeString(g.manifest.GeneratedAt) + `</div>`)

	// 0.项目介绍（手动维护；默认显示该面板，运行时从 project-intro.md 读取最新内容并渲染，内嵌快照仅作加载失败回退）
	intro := g.loadProjectIntro()
	sb.WriteString(`<section class="intro-box panel active" id="panel-intro"><div id="project-intro-body">` + introToHTML(intro) + `</div></section>`)

	sb.WriteString(g.authChapterHTML())

	// 每个路由组：读取 md 文件并转换为 html（按采集顺序编号）
	for i, grp := range g.manifest.Groups {
		num := strconv.Itoa(i + 1)
		data, err := os.ReadFile(filepath.Join(docsEntryDir(g.entry), grp.File))
		if err != nil {
			sb.WriteString(`<section class="group panel" id="group-` + grp.Name + `"><h2>` + num + `、` + html.EscapeString(grp.Name + " " + grp.Comment) + `</h2><p>文档缺失，请调用 gen_api 重新生成。</p></section>`)
			continue
		}
		sb.WriteString(`<section class="group panel" id="group-` + grp.Name + `">`)
		sb.WriteString(mdGroupToHTML(string(data), grp, num))
		sb.WriteString(`</section>`)
	}

	// 待补充清单
	sb.WriteString(`<div class="pending-box panel" id="panel-pending"><h2>出参含义待补充清单（` + strconv.Itoa(len(g.manifest.Pending)) + `）</h2>`)
	if len(g.manifest.Pending) == 0 {
		sb.WriteString(`<p>无，全部出参字段含义已补充。</p>`)
	} else {
		sb.WriteString(`<table class="api-block" style="width:100%"><tr><th>接口</th><th>字段</th></tr>`)
		for _, p := range g.manifest.Pending {
			sb.WriteString(`<tr><td>` + html.EscapeString(p.Path) + `</td><td>` + html.EscapeString(p.Field) + `</td></tr>`)
		}
		sb.WriteString(`</table>`)
	}
	sb.WriteString(`</div>`)

	sb.WriteString(`</div></main></div>
<script>
// 生成时内嵌的项目介绍快照：仅用于 file:// 直接打开等无法读取 project-intro.md 的场景
var INTRO_SNAPSHOT = ` + jsStringLiteral(intro) + `;
// 面板切换：右侧内容区同一时刻只显示一个章节
function showPanel(id) {
  document.querySelectorAll('.panel').forEach(function (p) { p.classList.remove('active'); });
  var t = document.getElementById(id);
  if (t) t.classList.add('active');
  document.querySelector('.content').scrollTop = 0;
}
function setActive(el) {
  document.querySelectorAll('.intro-link, .nav-link, .group-apis a').forEach(function (x) { x.classList.remove('active'); });
  if (el) el.classList.add('active');
}
// 点击路由组标题：显示该组面板，并切换展开/收起子列表
function openGroup(head, panelId) {
  showPanel(panelId);
  setActive(null);
  var ul = head.nextElementSibling;
  if (ul.classList.contains('closed')) {
    ul.classList.remove('closed');
    head.classList.remove('closed');
  } else {
    ul.classList.add('closed');
    head.classList.add('closed');
  }
}
// 点击具体接口：显示该组面板并滚动到接口位置
function openApi(a, panelId, anchor) {
  showPanel(panelId);
  setActive(a);
  var ul = a.closest ? a.closest('ul.group-apis') : null;
  if (ul) {
    ul.classList.remove('closed');
    if (ul.previousElementSibling) ul.previousElementSibling.classList.remove('closed');
  }
  var t = document.getElementById(anchor);
  if (t) t.scrollIntoView({ block: 'start' });
}
// 搜索左侧菜单：匹配路由组名称/注释、接口路径（不搜索正文）。
// 只要组或组内任一接口命中，整个组（含全部子接口）都完整显示并自动展开。
function searchMenu() {
  var kw = document.getElementById('search-input').value.trim().toLowerCase();
  var groups = document.querySelectorAll('nav .group');
  var empty = document.getElementById('search-empty');
  var hit = 0;
  groups.forEach(function (g) {
    var head = g.querySelector('.group-head');
    var ul = g.querySelector('.group-apis');
    if (kw === '') {
      g.style.display = '';
      ul.querySelectorAll('a').forEach(function (a) { a.parentElement.style.display = ''; });
      hit++;
      return;
    }
    var matched = head.textContent.toLowerCase().indexOf(kw) !== -1;
    if (!matched) {
      var items = ul.querySelectorAll('a');
      for (var i = 0; i < items.length; i++) {
        var t = (items[i].textContent + ' ' + (items[i].title || '')).toLowerCase();
        if (t.indexOf(kw) !== -1) { matched = true; break; }
      }
    }
    if (matched) {
      // 命中：整组 + 全部子接口完整显示，并自动展开
      g.style.display = '';
      ul.querySelectorAll('a').forEach(function (a) { a.parentElement.style.display = ''; });
      ul.classList.remove('closed');
      head.classList.remove('closed');
      hit++;
    } else {
      g.style.display = 'none';
    }
  });
  empty.style.display = (kw !== '' && hit === 0) ? 'block' : 'none';
}
// ---------- 0. 项目介绍：实时读取同目录 project-intro.md 并渲染到右侧 ----------
var MD_TICK = String.fromCharCode(96);
var MD_FENCE = String.fromCharCode(96, 96, 96);
function escapeIntroHtml(s) {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}
function inlineIntroMd(s) {
  s = s.replace(new RegExp(MD_TICK + '([^' + MD_TICK + ']+)' + MD_TICK, 'g'), '<code>$1</code>');
  s = s.replace(/\*\*([^*]+)\*\*/g, '<b>$1</b>');
  s = s.replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, '<a href="$2" target="_blank">$1</a>');
  return s;
}
function splitIntroTableRow(row) {
  var r = row.trim().replace(/^\|/, '').replace(/\|$/, '');
  return r.split('|').map(function (c) { return c.trim(); });
}
function isIntroTableSep(cells) {
  if (!cells.length) return false;
  for (var i = 0; i < cells.length; i++) {
    if (!/^:?-{2,}:?$/.test(cells[i])) return false;
  }
  return true;
}
// 简易 markdown 渲染：标题、引用、列表、表格、代码块、分隔线、段落、行内 code/bold/链接
function renderIntroMarkdown(md) {
  var lines = String(md || '').replace(/\r\n?/g, '\n').split('\n');
  var out = [];
  var i = 0;
  var isListLine = function (t) { return /^[-*+]\s+/.test(t) || /^\d+[.、]\s+/.test(t); };
  var isSpecial = function (t) {
    return t === '' || t.indexOf(MD_FENCE) === 0 || t.charAt(0) === '|' || t.charAt(0) === '>' ||
      /^#{1,6}\s+/.test(t) || isListLine(t) || /^([-*_])(\s*\1){2,}$/.test(t);
  };
  while (i < lines.length) {
    var t = lines[i].trim();
    if (t === '') { i++; continue; }
    // 代码块
    if (t.indexOf(MD_FENCE) === 0) {
      var code = [];
      i++;
      while (i < lines.length && lines[i].trim().indexOf(MD_FENCE) !== 0) {
        code.push(escapeIntroHtml(lines[i]));
        i++;
      }
      if (i < lines.length) i++;
      out.push('<pre><code>' + code.join('\n') + '</code></pre>');
      continue;
    }
    // 表格
    if (t.charAt(0) === '|') {
      var rows = [];
      while (i < lines.length && lines[i].trim().charAt(0) === '|') {
        rows.push(lines[i].trim());
        i++;
      }
      var cellsList = rows.map(splitIntroTableRow);
      var html = '<table>';
      var start = 0;
      if (cellsList.length > 1 && isIntroTableSep(cellsList[1])) {
        html += '<thead><tr>' + cellsList[0].map(function (c) { return '<th>' + inlineIntroMd(escapeIntroHtml(c)) + '</th>'; }).join('') + '</tr></thead>';
        start = 2;
      }
      html += '<tbody>';
      for (var r = start; r < cellsList.length; r++) {
        if (isIntroTableSep(cellsList[r])) continue;
        html += '<tr>' + cellsList[r].map(function (c) { return '<td>' + inlineIntroMd(escapeIntroHtml(c)) + '</td>'; }).join('') + '</tr>';
      }
      html += '</tbody></table>';
      out.push(html);
      continue;
    }
    // 标题
    var hm = t.match(/^(#{1,6})\s+(.*)$/);
    if (hm) {
      var tag = hm[1].length === 1 ? 'h2' : (hm[1].length === 2 ? 'h3' : (hm[1].length === 3 ? 'h4' : 'h5'));
      out.push('<' + tag + '>' + inlineIntroMd(escapeIntroHtml(hm[2])) + '</' + tag + '>');
      i++;
      continue;
    }
    // 引用
    if (t.charAt(0) === '>') {
      var q = [];
      while (i < lines.length && lines[i].trim().charAt(0) === '>') {
        q.push(inlineIntroMd(escapeIntroHtml(lines[i].trim().replace(/^>\s?/, ''))));
        i++;
      }
      out.push('<blockquote>' + q.join('<br>') + '</blockquote>');
      continue;
    }
    // 分隔线
    if (/^([-*_])(\s*\1){2,}$/.test(t)) { out.push('<hr>'); i++; continue; }
    // 列表（无序 / 有序）
    if (isListLine(t)) {
      var ordered = /^\d+[.、]\s+/.test(t);
      var itemRe = ordered ? /^\d+[.、]\s+/ : /^[-*+]\s+/;
      var items = [];
      while (i < lines.length && itemRe.test(lines[i].trim())) {
        items.push('<li>' + inlineIntroMd(escapeIntroHtml(lines[i].trim().replace(itemRe, ''))) + '</li>');
        i++;
      }
      out.push((ordered ? '<ol>' : '<ul>') + items.join('') + (ordered ? '</ol>' : '</ul>'));
      continue;
    }
    // 段落：连续普通行合并为一个段落
    var para = [];
    while (i < lines.length && !isSpecial(lines[i].trim())) {
      para.push(inlineIntroMd(escapeIntroHtml(lines[i].trim())));
      i++;
    }
    if (para.length) {
      out.push('<p>' + para.join('<br>') + '</p>');
    } else {
      i++;
    }
  }
  return out.join('\n');
}
// 读取 project-intro.md（优先实时读取；file:// 直接打开被浏览器拦截时回退内嵌快照）
function loadProjectIntro() {
  var body = document.getElementById('project-intro-body');
  if (!body) return;
  var render = function (md) { body.innerHTML = renderIntroMarkdown(md); };
  var fallback = function () {
    if (typeof INTRO_SNAPSHOT === 'string' && INTRO_SNAPSHOT.trim() !== '') render(INTRO_SNAPSHOT);
  };
  if (typeof fetch !== 'function') { fallback(); return; }
  fetch('project-intro.md?t=' + Date.now(), { cache: 'no-store' })
    .then(function (r) { if (!r.ok) throw new Error('HTTP ' + r.status); return r.text(); })
    .then(render)
    .catch(fallback);
}
// 点击“0. 项目介绍”：显示面板并重新读取 project-intro.md
function openIntro(el) {
  showPanel('panel-intro');
  setActive(el);
  loadProjectIntro();
}
// 打开页面时默认选中第一个菜单“0. 项目介绍”，并自动载入内容
window.addEventListener('DOMContentLoaded', function () {
  setActive(document.querySelector('.intro-link'));
  showPanel('panel-intro');
  loadProjectIntro();
});
// 左右分隔条拖动：调整侧边栏宽度（200px ~ 屏宽的一半）
(function () {
  var resizer = document.getElementById('resizer');
  var sidebar = document.querySelector('.sidebar');
  var startX = 0, startW = 0, dragging = false;
  resizer.addEventListener('mousedown', function (e) {
    dragging = true;
    startX = e.clientX;
    startW = sidebar.getBoundingClientRect().width;
    resizer.classList.add('dragging');
    document.body.classList.add('resizing');
    e.preventDefault();
  });
  document.addEventListener('mousemove', function (e) {
    if (!dragging) return;
    var w = startW + (e.clientX - startX);
    var max = Math.floor(window.innerWidth / 2);
    if (w < 200) w = 200;
    if (w > max) w = max;
    sidebar.style.width = w + 'px';
    sidebar.style.minWidth = w + 'px';
  });
  document.addEventListener('mouseup', function () {
    if (!dragging) return;
    dragging = false;
    resizer.classList.remove('dragging');
    document.body.classList.remove('resizing');
  });
})();
</script>
</body>
</html>`)

	return os.WriteFile(filepath.Join(docsEntryDir(g.entry), "index.html"), []byte(sb.String()), 0666)
}

// projectIntroPath 项目介绍文件（手动维护，不存在时自动生成模板）
func (g *Generator) projectIntroPath() string {
	return filepath.Join(docsEntryDir(g.entry), "project-intro.md")
}

// ensureProjectIntro 检测项目介绍文件：不存在则生成简单模板；已存在（可能已被手动编写）直接跳过
func (g *Generator) ensureProjectIntro() {
	path := g.projectIntroPath()
	if _, err := os.Stat(path); err == nil {
		return
	}
	intro := `# 项目介绍

> 本章为手动维护内容：请直接编辑 docs-api/` + g.entry + `/project-intro.md，重新生成接口文档时不会被覆盖。

## 基本信息

- 项目名称：
- 项目版本：
- 维护人员：
- 最近更新：

## 项目简介

（请在此简要描述项目的业务背景、服务对象与核心功能）

## 技术栈

- 后端：Go + Gin + GORM
- 数据库：MySQL
- 中间件：Redis、RabbitMQ

## 快速开始

（请描述如何启动服务、登录账号获取方式、访问地址等）

## 注意事项

（其他需要阅读者了解的信息，如：授权流程、部署要求等）
`
	if err := os.WriteFile(path, []byte(intro), 0666); err != nil {
		fmt.Println("[gen-api] 警告：生成项目介绍模板失败：", err.Error())
		return
	}
	fmt.Println("[gen-api] 已生成项目介绍模板：docs-api/" + g.entry + "/project-intro.md（可手动编辑，重新生成时不会被覆盖）")
}

// loadProjectIntro 读取项目介绍内容（不存在时返回空）
func (g *Generator) loadProjectIntro() string {
	data, err := os.ReadFile(g.projectIntroPath())
	if err != nil {
		return ""
	}
	return string(data)
}

// introToHTML 项目介绍的简易 md 转 html（标题、引用、列表、段落）
func introToHTML(md string) string {
	var sb strings.Builder
	inList := false
	closeList := func() {
		if inList {
			sb.WriteString(`</ul>`)
			inList = false
		}
	}
	for _, line := range strings.Split(md, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case t == "":
			closeList()
		case strings.HasPrefix(t, "# "):
			closeList()
			sb.WriteString(`<h2>` + html.EscapeString(strings.TrimPrefix(t, "# ")) + `</h2>`)
		case strings.HasPrefix(t, "## "):
			closeList()
			sb.WriteString(`<h3>` + html.EscapeString(strings.TrimPrefix(t, "## ")) + `</h3>`)
		case strings.HasPrefix(t, "### "):
			closeList()
			sb.WriteString(`<h3>` + html.EscapeString(strings.TrimPrefix(t, "### ")) + `</h3>`)
		case strings.HasPrefix(t, "> "):
			closeList()
			sb.WriteString(`<blockquote>` + html.EscapeString(strings.TrimPrefix(t, "> ")) + `</blockquote>`)
		case strings.HasPrefix(t, "- "):
			if !inList {
				sb.WriteString(`<ul>`)
				inList = true
			}
			sb.WriteString(`<li>` + html.EscapeString(strings.TrimPrefix(t, "- ")) + `</li>`)
		default:
			closeList()
			sb.WriteString(`<p>` + html.EscapeString(t) + `</p>`)
		}
	}
	closeList()
	return sb.String()
}

// jsStringLiteral 将字符串转为可安全内嵌到 <script> 中的 JS 字符串字面量
func jsStringLiteral(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	out := strings.ReplaceAll(string(b), "</", `<\/`)
	out = strings.ReplaceAll(out, "<!--", `<\!--`)
	return out
}

// authChapterHTML 第一章：接口授权说明（grpc 入口无登录鉴权，显示入口说明）
func (g *Generator) authChapterHTML() string {
	if g.entry == "grpc" {
		return `<div class="auth-box panel" id="panel-auth"><h2>入口说明</h2><ol><li>当前文档对应 <b>grpc</b> 入口（cmd/grpc/main.go），服务定义来源于 <code>routers/grpc.go</code> 的 pb 服务注册。</li><li>grpc 方法没有 HTTP 验证器与登录鉴权，请求方式统一标注为 GRPC，消息体结构请参见对应的 proto（pb）定义文件。</li></ol></div>`
	}
	tokenExpire := variable.ConfigYml.GetInt64("Token.JwtTokenCreatedExpireAt")
	refreshAllow := variable.ConfigYml.GetInt64("Token.JwtTokenRefreshAllowSec")
	captchaIdKey := variable.ConfigYml.GetString("Captcha.captchaId")
	captchaValueKey := variable.ConfigYml.GetString("Captcha.captchaValue")
	loginPath, refreshPath := "/admin/users/login", "/admin/users/refreshtoken"
	for _, r := range g.routes {
		if strings.HasSuffix(r.Path, "/users/login") {
			loginPath = r.Path
		}
		if strings.HasSuffix(r.Path, "/users/refreshtoken") {
			refreshPath = r.Path
		}
	}
	var sb strings.Builder
	sb.WriteString(`<div class="auth-box panel" id="panel-auth"><h2>一、接口授权说明</h2><ol>`)
	sb.WriteString(`<li><b>获取验证码</b>：GET <code>/captcha/</code> 返回验证码 id 与图片地址，登录前必须先获取。</li>`)
	sb.WriteString(`<li><b>登录获取 token</b>：POST <code>` + html.EscapeString(loginPath) + `</code> 表单：<code>` + captchaIdKey + `</code>、<code>` + captchaValueKey + `</code>、<code>user_name</code>、<code>pass</code>。</li>`)
	sb.WriteString(`<li><b>请求携带 token</b>：Header <code>Authorization: Bearer &lt;token&gt;</code>，有效期 ` + strconvI64(tokenExpire) + ` 秒。</li>`)
	sb.WriteString(`<li><b>刷新 token</b>：POST <code>` + html.EscapeString(refreshPath) + `</code>，过期后 ` + strconvI64(refreshAllow) + ` 秒内可用旧 token 换新 token。</li>`)
	sb.WriteString(`<li><b>接口权限</b>：按用户所属组织机构节点 + 接口路径 + 请求方式校验（casbin），无权限返回 HTTP 405。</li>`)
	sb.WriteString(`<li><b>统一响应格式与错误码</b>：<code>{"code":200,"msg":"Success","data":{}}</code>；200 成功、401 token 失效、405 无接口权限、400 参数校验失败。</li>`)
	sb.WriteString(`</ol></div>`)
	return sb.String()
}

func apiMethodClass(method string) string {
	switch method {
	case "GET":
		return "get"
	case "POST":
		return "post"
	case "PUT":
		return "put"
	case "DELETE":
		return "del"
	case "GRPC":
		return "grpc"
	}
	return "get"
}

// mdGroupToHTML 将本工具生成的路由组 markdown（格式固定）转换为 html 片段。
// 首行 "# group comment" 转为组标题 h2，其余按固定结构转换：
// <a id="..."></a> 锚点、### 接口名称、键值行、表格、```json 代码块。
func mdGroupToHTML(md string, grp ManifestGroup, num string) string {
	lines := strings.Split(md, "\n")
	var sb strings.Builder
	inCode := false
	var tableRows []string

	flushTable := func() {
		if len(tableRows) == 0 {
			return
		}
		sb.WriteString(`<table><tr>`)
		head := splitMdRow(tableRows[0])
		for _, c := range head {
			sb.WriteString(`<th>` + html.EscapeString(c) + `</th>`)
		}
		sb.WriteString(`</tr>`)
		for _, row := range tableRows[1:] {
			if isMdSeparatorRow(row) {
				continue
			}
			sb.WriteString(`<tr>`)
			for _, c := range splitMdRow(row) {
				sb.WriteString(`<td>` + html.EscapeString(c) + `</td>`)
			}
			sb.WriteString(`</tr>`)
		}
		sb.WriteString(`</table>`)
		tableRows = nil
	}

	firstLine := true
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "```") {
			flushTable()
			if inCode {
				sb.WriteString(`</code></pre>`)
			} else {
				sb.WriteString(`<pre><code>`)
			}
			inCode = !inCode
			continue
		}
		if inCode {
			sb.WriteString(html.EscapeString(line) + "\n")
			continue
		}
		// 表格行收集
		if strings.HasPrefix(line, "|") {
			tableRows = append(tableRows, line)
			continue
		}
		flushTable()

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if firstLine && strings.HasPrefix(trimmed, "# ") {
			// 组标题（带采集顺序编号）
			sb.WriteString(`<h2>` + num + `、` + html.EscapeString(strings.TrimPrefix(trimmed, "# ")) + `</h2>`)
			firstLine = false
			continue
		}
		firstLine = false
		if strings.HasPrefix(trimmed, `<a id="`) && strings.HasSuffix(trimmed, `"></a>`) {
			// 锚点原样保留，保证导航链接可跳转
			id := strings.TrimSuffix(strings.TrimPrefix(trimmed, `<a id="`), `"></a>`)
			sb.WriteString(`<a id="` + html.EscapeString(id) + `"></a>`)
			continue
		}
		if strings.HasPrefix(trimmed, "### ") {
			sb.WriteString(`<div class="api-block"><h3>` + html.EscapeString(strings.TrimPrefix(trimmed, "### ")) + `</h3>`)
			continue
		}
		// 键值行：GET /path、鉴权：、提交格式、相关数据表、审计日志、入参：、出参：、出参来源：
		switch {
		case strings.HasPrefix(trimmed, "鉴权：") || strings.HasPrefix(trimmed, "审计日志："):
			sb.WriteString(`<div class="api-line">` + html.EscapeString(trimmed) + `</div>`)
		case strings.HasPrefix(trimmed, "相关数据表："):
			sb.WriteString(`<div class="api-line">` + html.EscapeString(trimmed) + `</div>`)
		case strings.HasPrefix(trimmed, "出参来源："):
			cls := "src"
			if !strings.Contains(trimmed, "真实采样") {
				cls += " warn"
			}
			sb.WriteString(`<div class="` + cls + `">` + html.EscapeString(trimmed) + `</div></div>`) // 结束 api-block
		case strings.HasPrefix(trimmed, "出参格式示例："):
			sb.WriteString(`<div class="src">` + html.EscapeString(trimmed) + `</div></div>`) // 结束 api-block
		case strings.HasPrefix(trimmed, "入参类型 -") || trimmed == "入参：" || trimmed == "出参：" || trimmed == "入参示例：" || trimmed == "（未获取出参）":
			sb.WriteString(`<div class="api-line"><b>` + html.EscapeString(trimmed) + `</b></div>`)
		default:
			sb.WriteString(`<div class="api-line">` + html.EscapeString(trimmed) + `</div>`)
		}
	}
	flushTable()
	if inCode {
		sb.WriteString(`</code></pre>`)
	}
	return sb.String()
}

func splitMdRow(row string) []string {
	row = strings.TrimSpace(row)
	row = strings.TrimPrefix(row, "|")
	row = strings.TrimSuffix(row, "|")
	parts := strings.Split(row, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func isMdSeparatorRow(row string) bool {
	return strings.Contains(row, "---")
}
