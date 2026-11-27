# Purpose: vendor Leaflet 1.9.4 (BSD-2-Clause) into web/vendor/leaflet so the NavPermis tab works without a CDN,
#          and print the zoom ranges of the SHOM public WMTS layers used by that tab.
# Triggered by: user request to add a detailed marine map of the Baie de La Trinite-sur-Mer in a 'NavPermis' tab.
$ErrorActionPreference = "Stop"
$web = Join-Path (Split-Path -Parent $PSScriptRoot) "web"
$dest = Join-Path $web "vendor\leaflet"
New-Item -ItemType Directory -Force (Join-Path $dest "images") | Out-Null
$base = "https://unpkg.com/leaflet@1.9.4/dist"
$files = @("leaflet.js", "leaflet.css", "images/layers.png", "images/layers-2x.png", "images/marker-icon.png", "images/marker-icon-2x.png", "images/marker-shadow.png")
foreach ($f in $files) {
  $target = Join-Path $dest $f
  Invoke-WebRequest -UseBasicParsing -Uri "$base/$f" -OutFile $target
  "{0,-28} {1,8} bytes" -f $f, (Get-Item $target).Length
}
Invoke-WebRequest -UseBasicParsing -Uri "https://raw.githubusercontent.com/Leaflet/Leaflet/v1.9.4/LICENSE" -OutFile (Join-Path $dest "LICENSE")
"LICENSE ok"

$cap = (Invoke-WebRequest -UseBasicParsing -Uri "https://services.data.shom.fr/INSPIRE/wmts?service=WMTS&version=1.0.0&request=GetCapabilities").Content
$layers = [regex]::Matches($cap, '<Layer>.*?</Layer>', 'Singleline') | % { $_.Value }
foreach ($id in @("LITTO3D_BZH_2018_2021_PYR_3857_WMTS", "MNT_COTIER_MORBIHAN_TANDEM_20m_PBMA_3857_WMTS", "BATHYELLI_ZH_PYR_PNG_3857_WMTS",
                  "BALISAGE_PYR_PNG_3857_WMTS", "TOPONYMIE_PYR_PNG_3857_WMTS", "INFORMATIONS_PORTUAIRES_PYR_PNG_3857_WMTS", "REGLEMENTATION_NAVIGATION_PYR_PNG_3857_WMTS")) {
  $l = $layers | ? { $_ -match "<ows:Identifier>$id</ows:Identifier>" } | Select -First 1
  if (-not $l) { "{0,-50} absent" -f $id; continue }
  $z = [regex]::Matches($l, '<TileMatrix>(\d+)</TileMatrix>') | % { [int]$_.Groups[1].Value }
  $title = [regex]::Match($l, '<ows:Title>([^<]+)</ows:Title>').Groups[1].Value
  "{0,-50} z{1}..z{2}  {3}" -f $id, ($z | Measure -Minimum).Minimum, ($z | Measure -Maximum).Maximum, $title
}
