# Purpose: probe free tile layers (OSM, OpenSeaMap, SHOM public WMTS) around the Baie de La Trinite-sur-Mer
#          to choose the background layers of the 'NavPermis' tab. Downloads a few tiles for visual check.
# Triggered by: user request to find a detailed (marine) map of the bay for boat licence exercises.
$ErrorActionPreference = "Stop"
$out = Join-Path $PSScriptRoot "tiles_preview"
New-Item -ItemType Directory -Force $out | Out-Null
$ua = "NavCalcPFS-probe/0.1 (local educational tool)"

function TileXY($lat, $lon, $z) {
  $n = [math]::Pow(2, $z)
  $x = [math]::Floor(($lon + 180) / 360 * $n)
  $latR = $lat * [math]::PI / 180
  $y = [math]::Floor((1 - [math]::Log([math]::Tan($latR) + 1 / [math]::Cos($latR)) / [math]::PI) / 2 * $n)
  return @($x, $y)
}

# Centre de la baie (entre La Trinité et Quiberon) ~ 47°32'N 3°02'W
$lat = 47.55; $lon = -3.03
$z = 13
$xy = TileXY $lat $lon $z; $x = $xy[0]; $y = $xy[1]
"tile z=$z x=$x y=$y"

# Capabilities SHOM : style par défaut et format de chaque couche
$cap = (Invoke-WebRequest -UseBasicParsing -Uri "https://services.data.shom.fr/INSPIRE/wmts?service=WMTS&version=1.0.0&request=GetCapabilities" -UserAgent $ua).Content
$layerXml = [regex]::Matches($cap, '<Layer>.*?</Layer>', 'Singleline') | % { $_.Value }
function Info($id) {
  $l = $layerXml | ? { $_ -match "<ows:Identifier>$([regex]::Escape($id))</ows:Identifier>" } | Select -First 1
  if (-not $l) { return $null }
  $style = [regex]::Match($l, '<Style[^>]*>.*?<ows:Identifier>([^<]+)</ows:Identifier>', 'Singleline').Groups[1].Value
  $fmt = [regex]::Match($l, '<Format>([^<]+)</Format>').Groups[1].Value
  return @{ style = $style; format = $fmt }
}

$shom = @(
  "L3D_MAR_MORBIHAN_2015_PYR_3857_WMTS",
  "MNT_COTIER_MORBIHAN_TANDEM_20m_PBMA_3857_WMTS",
  "BATHYELLI_ZH_PYR_PNG_3857_WMTS",
  "BALISAGE_PYR_PNG_3857_WMTS",
  "TOPONYMIE_PYR_PNG_3857_WMTS",
  "INFORMATIONS_PORTUAIRES_PYR_PNG_3857_WMTS",
  "LITTO3D_BZH_2018_2021_PYR_3857_WMTS"
)
foreach ($id in $shom) {
  $i = Info $id
  if (-not $i) { "$id : absent"; continue }
  $ext = if ($i.format -match "jpeg") { "jpg" } else { "png" }
  $url = "https://services.data.shom.fr/INSPIRE/wmts?service=WMTS&version=1.0.0&request=GetTile&layer=$id&style=$($i.style)&format=$($i.format)&tilematrixset=3857&tilematrix=$z&tilerow=$y&tilecol=$x"
  $file = Join-Path $out "$id.$ext"
  try {
    $r = Invoke-WebRequest -UseBasicParsing -Uri $url -UserAgent $ua -OutFile $file -PassThru
    "{0,-55} {1} {2} {3} bytes style={4}" -f $id, $r.StatusCode, $r.Headers['Content-Type'], (Get-Item $file).Length, $i.style
  } catch { "{0,-55} FAIL {1}" -f $id, $_.Exception.Message }
}

foreach ($t in @(@("osm", "https://tile.openstreetmap.org/$z/$x/$y.png"), @("openseamap", "https://tiles.openseamap.org/seamark/$z/$x/$y.png"))) {
  $file = Join-Path $out "$($t[0]).png"
  try {
    $r = Invoke-WebRequest -UseBasicParsing -Uri $t[1] -UserAgent $ua -OutFile $file -PassThru
    "{0,-55} {1} {2} bytes" -f $t[0], $r.StatusCode, (Get-Item $file).Length
  } catch { "{0,-55} FAIL {1}" -f $t[0], $_.Exception.Message }
}
