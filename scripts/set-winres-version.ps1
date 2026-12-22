param(
    [Parameter(Mandatory = $true)]
    [ValidatePattern('^\d+\.\d+\.\d+(?:fix\d*|[-+][0-9A-Za-z.-]+)?$')]
    [string]$Version
)

$ErrorActionPreference = "Stop"
$isFix = $Version -match '^(\d+\.\d+\.\d+)fix(\d*)$'
$numericVersion = if ($isFix) {
    $revision = if ($Matches[2]) { [int]$Matches[2] } else { 1 }
    "$($Matches[1]).$revision"
} else { (($Version -split '[-+]', 2)[0]) + ".0" }
$repoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot ".."))
$targets = @(
    @{ Path = "cn-rt\cmd\dilmeterapi\winres\winres.json"; App = "DilmeterCN" },
    @{ Path = "cn-rt\cmd\dilmeterapi\winres-rt\winres.json"; App = "DilmeterRT" },
    @{ Path = "ot\cmd\dilmeterapi\winres\winres.json"; App = "DilmeterOT" }
)

foreach ($target in $targets) {
    $path = Join-Path $repoRoot $target.Path
    $document = Get-Content -LiteralPath $path -Raw -Encoding UTF8 | ConvertFrom-Json
    $versionInfo = $document.RT_VERSION.'#1'.'0000'
    $versionInfo.fixed.file_version = $numericVersion
    $versionInfo.fixed.product_version = $numericVersion
    $strings = $versionInfo.info.'0804'
    $strings.FileVersion = $numericVersion
    $strings.ProductVersion = if ($isFix) { $Version } else { $numericVersion }
    $strings.OriginalFilename = "$($target.App)-v$Version.exe"
    $json = $document | ConvertTo-Json -Depth 20
    [System.IO.File]::WriteAllText($path, $json + [Environment]::NewLine, [System.Text.UTF8Encoding]::new($false))
}

Write-Host "Updated Windows version metadata to $Version."
