$ErrorActionPreference = 'Stop'
$prefix = if ($env:PREFIX) { $env:PREFIX } else { Join-Path $HOME '.ator\bin' }
New-Item -ItemType Directory -Force -Path $prefix | Out-Null

if ((Test-Path 'go.mod') -and (Get-Command go -ErrorAction SilentlyContinue)) {
  go build -o (Join-Path $prefix 'ator.exe') .\cmd\ator
} elseif ($env:ATOR_RELEASE_URL) {
  $tmp = Join-Path ([System.IO.Path]::GetTempPath()) ('ator-' + [guid]::NewGuid())
  New-Item -ItemType Directory -Force -Path $tmp | Out-Null
  $archive = Join-Path $tmp 'ator.zip'
  Invoke-WebRequest -Uri $env:ATOR_RELEASE_URL -OutFile $archive
  Expand-Archive -Path $archive -DestinationPath $tmp -Force
  $binary = Get-ChildItem -Path $tmp -Filter 'ator.exe' -Recurse | Select-Object -First 1
  if (-not $binary) { throw 'Release archive does not contain ator.exe' }
  Copy-Item $binary.FullName (Join-Path $prefix 'ator.exe') -Force
  Remove-Item $tmp -Recurse -Force
} else {
  throw 'Run this script from an AToR checkout, or set ATOR_RELEASE_URL to a release archive.'
}
Write-Host "Installed ator to $prefix\ator.exe"
Write-Host "Add $prefix to PATH, then run: ator service install"
