# YumeBox 浅色与深色配色

浅色的标题栏、正文和表单输入框用白色，内容卡片、窗口外沿、设置侧栏和代理组用浅灰。深色卡片比页面亮一档。两套主题均用细描边标识当前配置和选中节点。主按钮和开启的开关在浅色下用近黑底，在深色下用近白底，文字、图标和滑块随底色反转。

## 工具栏取色

浅色工具栏取自参考截图。搜索框、Tab 轨道和工具按钮共用 `#F1F1F1`，静止时没有描边。未选中的标签、搜索图标和占位文字共用 `#86868B`。白色滑块上用 `#1D1D1F`，保留轻微投影。普通工具图标用 `#5C5C5E`，开启的网络模式图标用 `#30811E`，底色不变。深色主题沿用原有的深灰页面和卡片，滑块比轨道更亮。

## 取色参考

色值按每行用途的顺序排列。Gelatin 和 shadcn/ui 的中性 OKLCH 值、Geist 的 HSL 值已换算为 8 位 sRGB。Cursor 一行取自官网页面，编辑器主题可能不同。

| 来源 | 用途 | 浅色 | 深色 |
| --- | --- | --- | --- |
| [Cursor 官网](https://cursor.com/) · [样式表](https://cursor.com/marketing-static/_next/static/immutable/chunks/22j8s68f_stbv.css) | 页面 / 卡片 / 主按钮 | `#F7F7F4` / `#F2F1ED` / `#26251E` | `#14120B` / `#1B1913` / `#EDECEC` |
| [Gelatin UI 默认主题](https://gelatinui.com/r/gelatin-theme.json) | 页面 / 卡片 / 主按钮基色 | `#FAFAFA` / `#FCFCFC` / `#0A0A0A` | `#0A0A0A` / `#0E0E0E` / `#F3F3F3` |
| [shadcn/ui Neutral](https://ui.shadcn.com/docs/theming#default-theme-css) | 页面 / 卡片 / 主按钮 | `#FFFFFF` / `#FFFFFF` / `#171717` | `#0A0A0A` / `#171717` / `#E5E5E5` |
| [Vercel Geist](https://vercel.com/geist/colors) · [样式表](https://vercel.com/vc-ap-b3331f/_next/static/immutable/chunks/29anqgb-jx65s.css) | 默认底 / 次级底 / 主文字 | `#FFFFFF` / `#FAFAFA` / `#171717` | `#0A0A0A` / `#000000` / `#EDEDED` |
| [Radix Gray](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale) · [浅色](https://raw.githubusercontent.com/radix-ui/colors/main/src/light.ts) · [深色](https://raw.githubusercontent.com/radix-ui/colors/main/src/dark.ts) | 控件默认 / 悬停 / 按下或选中 | `#F0F0F0` / `#E8E8E8` / `#E0E0E0` | `#222222` / `#2A2A2A` / `#313131` |

Cursor 官网的浅色卡片比页面暗，shadcn/ui 默认两者同白。YumeBox 首页用分隔线划分内容，保留白色页面。配置和设置页用浅灰色块区分卡片。

## 控件状态

- **Tab 用滑块标记当前项**，悬停时只加强文字或图标。Gelatin 的 [Tabs](https://gelatinui.com/components/tabs) 和分段选择器共用[同一套样式](https://gelatinui.com/r/styles-segmented-track.json)，轨道叠加 6% 前景色。缩成图标时也要分清悬停和选中。
- **开关同时用位置和颜色表示状态**。[Gelatin Switch](https://gelatinui.com/components/switch) 的[默认样式](https://gelatinui.com/r/switch.json)在开启时将轨道切到主色。YumeBox 根据主题固定圆点颜色，避免轨道变色时圆点短暂消失。
- **主按钮的底色与前景色成对切换**。[Gelatin Button](https://gelatinui.com/r/button.json) 和 [shadcn/ui Button](https://github.com/shadcn-ui/ui/blob/main/apps/v4/registry/new-york-v4/ui/button.tsx) 都单独指定主按钮的前景色。YumeBox 用 `accentFill` 配 `onAccent`，次操作用描边或浅底。悬停、按下改变底色时，文字和图标保持可读。
- **按实际叠加后的底色检查对比度**。普通字号文字的参考值为 [4.5∶1](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html)。识别控件和状态所必需的图形与相邻底色的参考值为 [3∶1](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html)，例如开关滑块与轨道、键盘焦点轮廓与周围底色。

## YumeBox 实际色表

[主题定义](winc_themes.go)按用途配对设置浅色和深色。[主题映射](theme.go)将同一组颜色交给 mygo 的输入框、选择高亮、焦点和工具提示。八位色值的最后两位是透明度通道。

| 用途 | `palette` 字段 | 浅色 | 深色 |
| --- | --- | --- | --- |
| 窗口外沿、设置侧栏 | `frame` | `#F7F7F7` | `#2D2D31` |
| 标题栏与正文 / 外框线 | `card` / `cardBorder` | `#FFFFFF` / `#E6E6E6` | `#202024` / `#3B3B3E` |
| 内容卡片与详情面板 | `panel` | `#F7F7F7` | `#2D2D31` |
| 代理组 / 交替行 / 分隔线 | `group` / `stripe` / `divider` | `#F7F7F7` / `#F7F7F7` / `#00000012` | `#2D2D31` / `#27272B` / `#FFFFFF0F` |
| 代理节点 / 悬停 / 按下 | `node` / `nodeHover` / `nodePressed` | `#FFFFFF` / `#E9E9EB` / `#E0E1E6` | `#3A3A3E` / `#3F3F43` / `#565659` |
| 选中节点描边 | `text` | `#1C1C1C` | `#F3F3F5` |
| Ping 底色 / 文字 | `nodePing` / `nodePingText` | `#F0F0F3` / `#4E535A` | `#3B3B40` / `#BCBCC4` |
| 正文 / 次要文字 / 提示文字 | `text` / `textMuted` / `textFaint` | `#1C1C1C` / `#575757` / `#ADADAD` | `#F3F3F5` / `#BCBCC4` / `#9C9CA6` |
| 列表悬停 / 按下 / 选中 | `rowHover` / `rowPressed` / `rowSelected` | `#0000000B` / `#1C1C1C1A` / `#E4E4E4` | `#FFFFFF0D` / `#F3F3F51A` / `#444447` |
| 设置侧栏选中渐变起点 / 终点 | `rowSelected` / `selectionEnd` | `#E4E4E4` / `#EDEDED` | `#444447` / `#38383D` |
| 表单输入框、次按钮 / 悬停 / 按下 | `control` / `controlHover` / `controlPressed` | `#FFFFFF` / `#F7F7F7` / `#EAEAEA` | `#2C2C30` / `#39393C` / `#444447` |
| 悬停描边 / 焦点描边及强调图标 | `borderHover` / `accent` | `#B8B8B8` / `#085AB2` | `#656568` / `#80C0FF` |
| 工具栏与分段轨道 / 悬停 / 按下 | `track` / `trackHover` / `trackPressed` | `#F1F1F1` / `#EAEAEA` / `#E4E4E4` | `#303033` / `#39393C` / `#444447` |
| 未选中 Tab 与搜索提示 | `trackMuted` | `#86868B` | `#ADADB5` |
| 选中 Tab 滑块 / 文字 | `tabFill` / `tabText` | `#FFFFFF` / `#1D1D1F` | `#48484A` / `#F3F3F5` |
| 工具图标 / 启用状态 | `toolIcon` / `toolActive` | `#5C5C5E` / `#30811E` | `#BCBCC4` / `#69D4DE` |
| 主操作 / 悬停 / 按下 | `accentFill` / `accentHover` / `accentPressed` | `#111111` / `#2B2B2B` / `#3C3C3C` | `#F5F5F5` / `#E3E3E3` / `#D8D8D8` |
| 反色文字、图标与开关圆点 / 关闭的轨道 | `onAccent` / `switchOff` | `#FFFFFF` / `#8F8F8F` | `#111111` / `#727272` |
| 信息 / 错误 / 警告 / 成功 | `info` / `danger` / `attention` / `success` | `#0665C9` / `#AD1F2A` / `#C14C00` / `#00723E` | `#69B2FF` / `#FF8079` / `#F5B454` / `#69D4DE` |
| 遮罩 / 浮层 | `overlay` / `popover` | `#00000014` / `#FCFCFC` | `#00000066` / `#2C2C30` |
| 浮层近阴影 / 远阴影 | `cardShadow` / `floatShadow` | `#00000024` / `#00000024` | `#00000059` / `#00000073` |

## 使用与复核

- [窗口与卡片](workspace_cards.go)分两层。页面空态和标题栏延续页面底色，配置、日志、设置等卡片共用 `panel` 底色。页面和内容卡片均不使用投影。
- 设置侧栏选中项使用 105° 灰色渐变，随切页淡入淡出。当前配置卡片只用 `text` 绘制 1 个物理像素的轮廓，普通、悬停和按下时的底色均与未选中卡片一致。
- [Tab 和分段选择器](navigation.go)在文字和图标下方绘制 `tabFill` 滑块。选中项用 `tabText`，未选中项用 `trackMuted`。图标模式、快速反向切换和减少动态效果模式沿用同一规则。
- [开关和按钮](controls.go)共用主操作的三档底色。开关关闭时使用灰轨道，开启时使用主色轨道。浅色圆点始终为白色，深色圆点始终为近黑色。禁用只作用于对应控件。
- [代理节点](page_proxy.go)选中时保留 `node` 底色，用 `text` 绘制 0.75 个物理像素的内描边，文字和延迟标签保持原样。未测速的 Ping 使用独立底色。测速中和显示结果时，标签底色从 `panel` 向仪表或延迟文字颜色混入 10%。所有标签悬停和按下时分别混入 16% 和 22%。

下表按 sRGB 色值计算对比度，主按钮取普通、悬停和按下三态中的最低值。选中节点的直边按 75% 的像素覆盖率估算，剩余部分由节点和代理组底色各占一半。浅色工具栏按参考截图还原，未选中 Tab 和搜索提示的对比度为 3.21∶1，低于普通字号文字的 4.5∶1 参考值。

| 组合 | 浅色 | 深色 |
| --- | ---: | ---: |
| 正文 / 页面 | 17.04∶1 | 14.65∶1 |
| 正文 / 卡片 | 15.91∶1 | 12.38∶1 |
| 选中节点描边 / 节点底色 | 7.57∶1 | 6.44∶1 |
| 选中节点描边 / 代理组底色 | 7.07∶1 | 7.80∶1 |
| 未选中 Tab、搜索提示 / 工具栏底色 | 3.21∶1 | 5.90∶1 |
| 选中 Tab 文字 / 滑块 | 16.83∶1 | 8.23∶1 |
| 普通图标 / 工具栏底色 | 5.91∶1 | 6.97∶1 |
| 启用图标 / 工具栏底色 | 4.34∶1 | 7.56∶1 |
| 主按钮文字 / 主色底，最低 | 11.03∶1 | 13.25∶1 |
| 开关圆点 / 关闭轨道 | 3.23∶1 | 3.93∶1 |
