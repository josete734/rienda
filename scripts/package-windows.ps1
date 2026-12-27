$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
$framework = Join-Path $env:SystemRoot 'Microsoft.NET\Framework64\v4.0.30319'
$csc = Join-Path $framework 'csc.exe'
$work = Join-Path (Get-Location) ('build-windows.' + [guid]::NewGuid().ToString('N'))
$folder = Join-Path $work 'Rienda'
New-Item -ItemType Directory -Force -Path 'dist', "$folder\Runtime" | Out-Null
try {
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    & go build -trimpath -buildvcs=false '-ldflags=-s -w' -o "$folder\Runtime\rienda-core.exe" .
    if ($LASTEXITCODE) { throw 'Go build failed' }
    $references = @('UIAutomationClient', 'UIAutomationTypes', 'WindowsBase') | ForEach-Object {
        $path = Join-Path $framework "WPF\$_.dll"
        if (!(Test-Path $path)) { $path = Join-Path $framework "$_.dll" }
        "/reference:$path"
    }
    $common = @('/nologo', '/optimize+', '/platform:x64', '/codepage:65001', '/reference:System.Windows.Forms.dll',
        '/reference:System.Web.Extensions.dll', '/reference:System.Drawing.dll') + $references
    & $csc @common /target:winexe "/out:$folder\Rienda.exe" /win32icon:assets\Rienda.ico /win32manifest:native\windows\rienda.manifest native\windows\App.cs native\windows\Accessibility.cs
    if ($LASTEXITCODE) { throw 'Native app build failed' }
    & "$folder\Runtime\rienda-core.exe" --version
    if ($LASTEXITCODE) { throw 'Core smoke test failed' }
    if ($env:RIENDA_TEST_WINDOWS -eq '1') {
        & $csc @common /target:exe "/out:$work\Smoke.exe" tests\NativeSmoke.cs native\windows\Accessibility.cs
        if ($LASTEXITCODE) { throw 'Smoke test build failed' }
        & "$work\Smoke.exe"
        if ($LASTEXITCODE) { throw 'Native UI Automation test failed' }
    }
    Copy-Item LICENSE "$folder\LICENSE.txt"
    Copy-Item docs\windows.txt "$folder\README.txt"
    Compress-Archive -Path $folder -DestinationPath 'dist\Rienda-Windows-x64.zip' -Force
} finally {
    Remove-Item -LiteralPath $work -Recurse -Force
}
