# Purpose: lancer chaque cas de normalise_check_test.go dans un process séparé (timeout 5s)
# car certains peuvent boucler à l'infini.
# Demande : contrôler le comportement de Latitude.SetDeg(-100) / Longitude.SetDeg(-190).
$env:Path = "E:\bin\go\go\bin;" + $env:Path
Set-Location (Split-Path $PSScriptRoot -Parent)

$cases = @(
    "lat_-100", "lat_-135", "lat_-90", "lat_100", "lat_135", "lat_270",
    "lon_-190", "lon_-270", "lon_-180", "lon_190", "lon_350", "lon_540"
)
foreach ($c in $cases) {
    $out = go test ./.agent-scripts/ -run "TestNormaliseCheck/^$c`$" -timeout 5s -v 2>&1 | Out-String
    if ($out -match "RESULT (.+)") {
        $matches[1].Trim()
    } elseif ($out -match "timed out") {
        "$c : BOUCLE INFINIE (timeout)"
    } elseif ($out -match "panic: ([^\r\n]+)") {
        "$c : PANIC $($matches[1])"
    } else {
        "$c : ???`n$out"
    }
}
