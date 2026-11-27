# Purpose: build web/data/land.json (simplified world coastlines) for the navigation map tab.
# Triggered by: user request to build a Go web UI with a simplified map on top of navapi.
# Source: Natural Earth 110m land (public domain). Keeps outer rings only, 1 decimal precision.
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$url  = "https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_110m_land.geojson"
$geo  = (Invoke-WebRequest -UseBasicParsing -Uri $url).Content | ConvertFrom-Json
$inv  = [System.Globalization.CultureInfo]::InvariantCulture
function Ring($ring) {
  $pts = foreach ($p in $ring) { "[" + ([math]::Round($p[0],1)).ToString($inv) + "," + ([math]::Round($p[1],1)).ToString($inv) + "]" }
  "[" + ($pts -join ",") + "]"
}
$rings = New-Object System.Collections.Generic.List[string]
foreach ($f in $geo.features) {
  $g = $f.geometry
  if ($g.type -eq "Polygon")      { $rings.Add((Ring $g.coordinates[0])) }
  elseif ($g.type -eq "MultiPolygon") { foreach ($poly in $g.coordinates) { $rings.Add((Ring $poly[0])) } }
}
$out = "[" + ($rings -join ",") + "]"
[System.IO.File]::WriteAllText((Join-Path $root "web\data\land.json"), $out, (New-Object System.Text.UTF8Encoding($false)))
"rings: $($rings.Count)  bytes: $($out.Length)"
