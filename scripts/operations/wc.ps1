$ErrorActionPreference = 'Stop'
& python -B (Join-Path $PSScriptRoot 'wc.py') @args
exit $LASTEXITCODE
