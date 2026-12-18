# 桌面吃豆人

Windows 桌面小程序。运行之后会切到桌面，一只高分辨率的吃豆人把桌面上的图标一颗一颗吃掉。吃完最后一个，它会爆炸，这些图标飞散到新的位置。

快捷方式指向的程序不会被修改。程序只改图标在桌面上的位置。

## 下载

编好的 Windows 程序在 [Releases](https://github.com/hushtian/desk-fire/releases/latest) 里，可以直接下载：

[下载 desk-fire.exe](https://github.com/hushtian/desk-fire/releases/latest/download/desk-fire.exe)

下载后在 Windows 上双击运行。不需要安装 Go。当前版本是 [v1.0.1](https://github.com/hushtian/desk-fire/releases/tag/v1.0.1)。

## 直接运行

仓库里的程序路径是 `dist\desk-fire.exe`。

也可以在命令行里运行：

```
dist\desk-fire.exe
```

开始后会发生这些事：

1. 当前打开的窗口会被最小化，桌面露出来。
2. 吃豆人从屏幕外走进来，逐个吃掉桌面图标。吃的时候右上角会短暂显示「按 Esc 还原」。
3. 最后一个图标吃完后，吃豆人爆炸，图标飞到互不重叠的新位置。
4. 动画结束，桌面留下打乱后的图标。

动画大约十几秒，时间长短跟图标数量有关。桌面上没有图标时，程序会弹出提示并退出。

## 还原原来的排列

程序在开吃之前，会把每个图标的当前位置记到：

```
%APPDATA%\DeskFire\layout.json
```

有两种方式可以回到这次动画开始前的排列：

- 动画还在播放时，按 **Esc**。
- 动画已经结束，或者窗口被关掉了，再运行一次：

```
dist\desk-fire.exe --restore
```

如果上一次动画进行到一半就异常退出，下次再运行时会先按这份记录把图标放回去，然后再开始新的一轮。

`--restore` 在找不到这份记录时会提示「没有可还原的桌面布局」。

## 它动到的东西

- 桌面图标的位置，包括回收站和快捷方式。
- 桌面「自动排列」和「与网格对齐」。打乱后的位置要留在原地，所以动画成功结束时，对齐到网格会保持关闭。`--restore` 会把这两项恢复成动画开始前的状态。
- 上面的 `layout.json`。这里只保存图标名字和坐标，没有文件内容。

不会改动的东西：

- 快捷方式指向谁、图标文件本身、壁纸、任务栏。
- 桌面以外的窗口内容。那些窗口只是在开始时被最小化。

运行记录写在 `%TEMP%\desk-fire.log`。程序打不开桌面，或者还原失败时，先看这个文件。失败时屏幕上也会弹出一个错误框。

## 自己编译

需要 Windows 上的 Go。在仓库根目录执行：

```
go build -ldflags "-s -w -H windowsgui" -o dist\desk-fire.exe .
```

`-H windowsgui` 让它作为窗口程序启动，不会另外弹出一个黑色控制台。编译结果就是上面那个 `dist\desk-fire.exe`。同目录的 `rsrc_windows_amd64.syso` 是吃豆人图标，`go build` 会自动嵌进程序。
