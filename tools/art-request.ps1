param([Parameter(Mandatory)][string]$Batch, [string]$Root = 'D:\temp\slopdev-art')
$ErrorActionPreference = 'Stop'
$catalog = Get-Content "$PSScriptRoot/../data/operations_art.json" -Raw -Encoding UTF8 | ConvertFrom-Json
$items = @($catalog.items | Where-Object batch -eq $Batch)
if (!$items.Count -or $Batch -notmatch '^[0-9]+-[a-z-]+$' -or (Select-String -Path "$Root/batches.log" -SimpleMatch $Batch)) { throw 'Missing or reserved batch' }
$references = foreach ($item in $items) {
    foreach ($source in $item.references) {
        if ($source -notmatch '^[0-9]+-[a-z-]+/[a-z0-9-]+\.png$') { throw "Invalid reference $source" }
        Get-Item -LiteralPath "$Root/returns/$source" -ErrorAction Stop
    }
}
$rows = foreach ($item in $items) {
    $target = $item.id
    if ($item.revises) { $target = $item.revises.Split('/')[-1] }
    if ($item.options.Count -ne 3 -or !$item.draw -or !$catalog.families.($item.family)) {throw $item.id}
    foreach ($i in 0..2) {
        $file = "$($item.id)-$('abc'[$i]).png"
        "| $file | $($item.size) square | $($item.display) | assets/operations/$target.png | $($catalog.families.($item.family)) $($item.draw) $($item.options[$i]) |"
    }
}
$dir = "$Root/requests/$Batch"
New-Item -ItemType Directory -Path $dir,"$Root/returns/$Batch","$dir/reference" | Out-Null
Add-Content "$Root/batches.log" "$Batch  $(Get-Date -Format yyyy-MM-dd)  $($items.id -join ' ')  three each"
Copy-Item "$PSScriptRoot/../docs/art/capsule.png","$PSScriptRoot/../docs/art/medallions.png" "$dir/reference"
foreach ($source in $references) { Copy-Item -LiteralPath $source.FullName -Destination "$dir/reference" }
@(
    '---'
    "batch: $Batch"
    'status: open'
    "images: $($rows.Count)"
    if ($items.revises) { "revises: $($items.revises -join ', ')" }
    '---'
    "# Slopdev $Batch"
    ''
    "Return separate files to returns/$Batch/ and mark delivered when complete. Include optional NOTES.md. Three distinct choices per subject, never a contact sheet. Match A, B and C across the set where practical."
    ''
    $catalog.style
    ''
    'Check each single-layer PNG at the listed sizes on both blues, including alpha edges, job recognition and silhouette. Preserve transparent padding.'
    ''
    '| File | Canvas px | Display px | Selected destination | Direction |'
    '| --- | --- | --- | --- | --- |'
    $rows
) | Set-Content -Encoding UTF8 "$dir/REQUEST.tmp"
Rename-Item "$dir/REQUEST.tmp" REQUEST.md
