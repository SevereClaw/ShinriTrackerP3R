# Installs the real Shinri Tracker on a test machine and walks through the life of the theme.
# Usage: windows.ps1 FOLDER with p3r.exe (version 1.0.0, updates from localhost) and next.exe (version 9.9.9)
param($folder)
$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"
$home3 = "$env:LOCALAPPDATA\ShinriTrackerP3R"
$run = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Run"

function Wait-For($name, $condition, $seconds = 60) {
    for ($i = 0; $i -lt $seconds * 2; $i++) {
        if (& $condition) { "ok: $name"; return }
        Start-Sleep -Milliseconds 500
    }
    Get-Content "$home3\log.txt" -ErrorAction SilentlyContinue
    throw "failed: $name"
}
function Get-Theme {
    try { $text = [Text.Encoding]::Latin1.GetString([IO.File]::ReadAllBytes($tracker)) } catch { return "busy" }
    $offset = [BitConverter]::ToInt32([Text.Encoding]::Latin1.GetBytes($text.Substring(60, 4)), 0)
    $at = $text.IndexOf(".p3r", $offset)
    if ($at -lt 0 -or $at -gt 1024) { return "" }
    $start = [BitConverter]::ToInt32([Text.Encoding]::Latin1.GetBytes($text.Substring($at + 20, 4)), 0)
    $text.Substring($start, 32).Trim([char]0)
}
function Get-Tracker { Get-Process "shinri-tracker*" -ErrorAction SilentlyContinue }
# Start-Process -Wait would also wait for the programs that this one starts.
function Invoke-Program($path, $arguments) {
    $process = Start-Process $path $arguments -PassThru
    $null = $process.Handle
    if (-not $process.WaitForExit(60000)) { throw "$path $arguments did not end" }
    $process
}
function Invoke-Theme($path, $arguments) {
    $process = Invoke-Program $path $arguments
    if ($process.ExitCode -ne 0) { Get-Content "$home3\log.txt"; throw "$arguments ended with $($process.ExitCode)" }
}
function Save-Screen($name) {
    Add-Type -AssemblyName System.Windows.Forms, System.Drawing
    $area = [Windows.Forms.SystemInformation]::VirtualScreen
    $image = New-Object Drawing.Bitmap $area.Width, $area.Height
    [Drawing.Graphics]::FromImage($image).CopyFromScreen(0, 0, 0, 0, $image.Size)
    $image.Save("$folder\$name.png")
    $count = @{}
    for ($x = 0; $x -lt $image.Width; $x += 2) {
        for ($y = 0; $y -lt $image.Height; $y += 2) { $count[$image.GetPixel($x, $y).ToArgb() -band 0xffffff]++ }
    }
    $count
}

Add-Type -ReferencedAssemblies System.Drawing.Common, System.Drawing.Primitives, System.Runtime -TypeDefinition @"
using System; using System.Runtime.InteropServices;
public static class Native {
    [DllImport("user32.dll")] public static extern IntPtr SendMessage(IntPtr window, int message, IntPtr kind, IntPtr zero);
    [DllImport("user32.dll", EntryPoint = "GetClassLongPtrW")] public static extern IntPtr GetClass(IntPtr window, int index);
}
"@
function Test-Icon($name, $bitmap) {
    $gold = 0; $blue = 0
    for ($x = 0; $x -lt $bitmap.Width; $x++) {
        for ($y = 0; $y -lt $bitmap.Height; $y++) {
            $c = $bitmap.GetPixel($x, $y)
            if ($c.A -lt 128) { continue }
            if ($c.R -gt $c.B + 60) { $gold++ } elseif ($c.B -gt $c.R + 60) { $blue++ }
        }
    }
    "icon of ${name}: $($bitmap.Width) px, $blue blue, $gold gold"
    if ($gold -gt 0 -or $blue -lt 20) { throw "the icon of $name is not replaced" }
}

# Lets ui.mjs look into the window of the tracker. WebView2 ignores the environment of administrators.
$policy = "HKLM:\Software\Policies\Microsoft\Edge\WebView2\AdditionalBrowserArguments"
New-Item $policy -Force | Out-Null
Set-ItemProperty $policy "shinri-tracker.exe" "--remote-debugging-port=9333"
function Invoke-Button($text, $press = "") {
    node "$folder\ui.mjs" $text $press
    if ($LASTEXITCODE -ne 0) { Get-Content "$home3\log.txt"; throw "the button does not show: $text" }
}

$missing = Invoke-Program "$folder\p3r.exe" "--silent"
if ($missing.ExitCode -ne 1) { throw "installed without the tracker" }

$info = Invoke-RestMethod "https://shinrireviews.com/rapi/tracker/update.json"
$info | ConvertTo-Json -Depth 5
$url = if ($info.url) { $info.url } else { $info.platforms."windows-x86_64".url }
Invoke-WebRequest $url -OutFile "$folder\tracker-setup.exe"
$null = Invoke-Program "$folder\tracker-setup.exe" "/S"
$tracker = "$env:LOCALAPPDATA\Shinri Tracker\shinri-tracker.exe"
Wait-For "tracker installed" { Test-Path $tracker }
$original = "$folder\original.exe"
Copy-Item $tracker $original

Invoke-Theme "$folder\p3r.exe" "--silent"
if ((Get-Theme) -ne "1.0.0") { throw "no theme" }
Wait-For "tracker runs with the theme" { Get-Tracker }
$null = Save-Screen "opening"
Start-Sleep 8
$colors = Save-Screen "theme"
$cyan, $gold = $colors[0x45d9ff], $colors[0xebcb7c]
"pixels on the screen: $([int]$cyan) cyan, $([int]$gold) gold"
if ($cyan -lt 50 -or $gold -gt $cyan) { throw "the theme is not visible" }
if (-not (Get-Tracker)) { throw "the tracker ended" }
Add-Type -AssemblyName System.Drawing
Test-Icon "the file" ([Drawing.Icon]::ExtractAssociatedIcon($tracker).ToBitmap())
$window = (Get-Tracker | Where-Object MainWindowHandle | Select-Object -First 1).MainWindowHandle
foreach ($kind in 0, 1, 2) {
    $icon = [Native]::SendMessage($window, 0x7f, $kind, 0)
    if ($icon -ne 0) { Test-Icon "the window ($kind)" ([Drawing.Icon]::FromHandle($icon).ToBitmap()) } else { "window icon ${kind}: none" }
}
if (-not (Get-ItemProperty $run).ShinriTrackerP3R) { throw "no start at sign-in" }
function Get-Status { try { Get-Content "$home3\status.json" -Raw | ConvertFrom-Json } catch { } }
Wait-For "status tells that the tracker runs" { $s = Get-Status; $s.running -and (Get-Tracker).Id -contains $s.pid -and $s.theme -eq "p3" }
node "$folder\ui.mjs" --theme p5
Wait-For "status follows the theme" { (Get-Status).theme -eq "p5" }
node "$folder\ui.mjs" --theme p3
Wait-For "status follows the theme back" { (Get-Status).theme -eq "p3" }

Get-Tracker | Stop-Process -Force
Wait-For "status tells that the tracker is closed" { $s = Get-Status; $s -and -not $s.running }
Copy-Item $original $tracker -Force
(Get-Item $tracker).LastWriteTime = Get-Date
$plain = (Start-Process $tracker -PassThru).Id
Wait-For "theme is back after an update of the tracker" { (Get-Theme) -eq "1.0.0" }
Wait-For "tracker restarted" { $now = Get-Tracker; $now -and $now.Id -notcontains $plain }

$hash = (Get-FileHash "$folder\next.exe").Hash.ToLower()
New-Item "$folder\www" -ItemType Directory -Force | Out-Null
Copy-Item "$folder\next.exe" "$folder\www\ShinriTrackerP3R.exe"
$release = @{ tag_name = "v9.9.9"; assets = @(@{ name = "ShinriTrackerP3R.exe"; browser_download_url = "http://127.0.0.1:8123/ShinriTrackerP3R.exe"; digest = "sha256:$hash" }) }
$release | ConvertTo-Json -Depth 5 | Set-Content "$folder\www\latest.json"
$server = Start-Process python "-m http.server 8123 --bind 127.0.0.1 --directory `"$folder\www`"" -PassThru -WindowStyle Hidden
Start-Sleep 2
Invoke-Button "Проверить обновления|Check for updates" "press"
Wait-For "program updated itself" { (Get-FileHash "$home3\ShinriTrackerP3R.exe").Hash -eq $hash }
Wait-For "new theme applied" { (Get-Theme) -eq "9.9.9" }
Wait-For "notification" { (Get-Content "$home3\log.txt" -Raw) -match "notification shown" }
$plain = (Get-Tracker).Id
Invoke-Button "Перезапустить трекер|Restart the tracker"
$null = Save-Screen "restart"
Invoke-Button "Перезапустить трекер|Restart the tracker" "press"
Wait-For "tracker restarted by the button" { $now = Get-Tracker; $now -and $now.Id -notcontains $plain }
Invoke-Button "P3R 9.9.9"
Invoke-Button "Проверить обновления|Check for updates" "press"
Invoke-Button "Новых версий нет|No new version"
Stop-Process $server

Invoke-Theme "$home3\ShinriTrackerP3R.exe" "--uninstall --silent"
if ((Get-FileHash $tracker).Hash -ne (Get-FileHash $original).Hash) { throw "the original is not back" }
if ((Get-ItemProperty $run).ShinriTrackerP3R) { throw "still starts at sign-in" }
Wait-For "program removed" { -not (Test-Path $home3) }
Get-Tracker | Stop-Process -Force
Start-Sleep 1
Get-ChildItem (Split-Path $tracker)
