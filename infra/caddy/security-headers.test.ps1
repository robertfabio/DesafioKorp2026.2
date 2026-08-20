param(
    [string]$BaseUri = "http://localhost:8080"
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$expectedHeaders = [ordered]@{
    "Content-Security-Policy" = "default-src 'self'; base-uri 'self'; connect-src 'self'; font-src 'self' data:; form-action 'self'; frame-ancestors 'none'; img-src 'self' data:; object-src 'none'; script-src 'self'; script-src-attr 'unsafe-hashes' 'sha256-MhtPZXr7+LpJUY5qtMutB+qWfQtMaPccfe7QXtCcEYc='; style-src 'self' 'unsafe-inline'"
    "Permissions-Policy"       = "camera=(), geolocation=(), microphone=()"
    "Referrer-Policy"          = "strict-origin-when-cross-origin"
    "X-Content-Type-Options"   = "nosniff"
    "X-Frame-Options"          = "DENY"
}

$paths = @(
    "/",
    "/api/inventory/v1/products?page=1&pageSize=1"
)

foreach ($path in $paths) {
    $uri = "{0}{1}" -f $BaseUri.TrimEnd("/"), $path
    $response = Invoke-WebRequest -Uri $uri -Method Get -UseBasicParsing

    if ($response.StatusCode -ne 200) {
        throw "Expected HTTP 200 from $uri, received $($response.StatusCode)."
    }

    foreach ($header in $expectedHeaders.GetEnumerator()) {
        $actual = $response.Headers[$header.Key] -join ", "
        if ($actual -ne $header.Value) {
            throw "Header '$($header.Key)' at $uri was '$actual'; expected '$($header.Value)'."
        }
    }

    if ($response.Headers["Server"]) {
        throw "Header 'Server' at $uri exposes '$($response.Headers["Server"] -join ", ")'."
    }
}

Write-Host "Security headers validated on static and proxied responses."
