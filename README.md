# 桌面吃豆人

一个 Windows 程序。它会切到桌面，让一只高分辨率的吃豆人把桌面图标一颗一颗吃掉，吃完最后一个之后爆炸，图标飞散到新的位置。

图标原来的排列会记在 `%APPDATA%\DeskFire\layout.json`。动画过程中按 Esc，或者事后运行 `--restore`，都会把图标放回原来的位置。

## 运行

双击 `dist\desk-fire.exe`，或者在命令行里：

```
desk-fire.exe
desk-fire.exe --restore
```

程序只动这一台电脑的桌面图标，不会改快捷方式本身指向的程序。

## 编译

需要 Windows 上的 Go。

```
go build -ldflags "-s -w -H windowsgui" -o dist\desk-fire.exe .
```

`-H windowsgui` 让程序以窗口程序启动，不会弹出黑色控制台。运行记录写在 `%TEMP%\desk-fire.log`。
