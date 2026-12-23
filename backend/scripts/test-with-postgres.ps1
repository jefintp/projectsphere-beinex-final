$ErrorActionPreference = 'Stop'

$environmentNames = @(
    'DB_HOST',
    'DB_PORT',
    'DB_NAME',
    'DB_USER',
    'DB_PASSWORD',
    'DB_SSLMODE',
    'DB_MAX_OPEN_CONNS',
    'DB_MAX_IDLE_CONNS',
    'DB_CONN_MAX_LIFETIME',
    'DB_CONNECT_TIMEOUT',
    'DB_MIGRATION_TIMEOUT',
    'PROJECTSPHERE_TEST_DATABASE_URL'
)
$originalEnvironment = @{}
foreach ($name in $environmentNames) {
    $originalEnvironment[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}

$containerName = "projectsphere-test-$([guid]::NewGuid().ToString('N'))"
$containerStarted = $false
$backendDirectory = Join-Path $PSScriptRoot '..'

try {
    $env:DB_HOST = '127.0.0.1'
    $env:DB_NAME = 'projectsphere_test'
    $env:DB_USER = 'projectsphere_test'
    $env:DB_PASSWORD = 'projectsphere_test'
    $env:DB_SSLMODE = 'disable'
    $env:DB_MAX_OPEN_CONNS = '5'
    $env:DB_MAX_IDLE_CONNS = '2'
    $env:DB_CONN_MAX_LIFETIME = '30m'
    $env:DB_CONNECT_TIMEOUT = '5s'
    $env:DB_MIGRATION_TIMEOUT = '2m'

    docker run --detach `
        --name $containerName `
        --publish '127.0.0.1::5432' `
        --tmpfs '/var/lib/postgresql/data:rw,size=1g' `
        --env 'POSTGRES_DB=projectsphere_test' `
        --env 'POSTGRES_USER=projectsphere_test' `
        --env 'POSTGRES_PASSWORD=projectsphere_test' `
        postgres:16
    if ($LASTEXITCODE -ne 0) {
        throw 'Failed to start the temporary PostgreSQL container.'
    }
    $containerStarted = $true

    $hostPortOutput = docker port $containerName '5432/tcp'
    if ($LASTEXITCODE -ne 0 -or -not $hostPortOutput) {
        throw 'Could not determine the temporary PostgreSQL host port.'
    }
    $env:DB_PORT = ($hostPortOutput -split ':')[-1]
    $env:PROJECTSPHERE_TEST_DATABASE_URL = "postgres://projectsphere_test:projectsphere_test@127.0.0.1:$($env:DB_PORT)/projectsphere_test?sslmode=disable"

    $ready = $false
    for ($attempt = 0; $attempt -lt 60; $attempt++) {
        docker exec $containerName pg_isready --username=projectsphere_test --dbname=projectsphere_test *> $null
        if ($LASTEXITCODE -eq 0) {
            $ready = $true
            break
        }

        $containerState = docker inspect --format '{{.State.Running}}' $containerName
        if ($LASTEXITCODE -ne 0 -or $containerState -ne 'true') {
            docker logs $containerName
            throw 'The temporary PostgreSQL container stopped before becoming ready.'
        }
        Start-Sleep -Seconds 1
    }
    if (-not $ready) {
        docker logs $containerName
        throw 'Timed out waiting for temporary PostgreSQL to become ready.'
    }

    Push-Location $backendDirectory
    try {
        go run ./cmd/migrate
        if ($LASTEXITCODE -ne 0) {
            throw 'Backend database migrations failed.'
        }

        go test -count=1 ./...
        if ($LASTEXITCODE -ne 0) {
            throw 'Backend tests failed.'
        }
    }
    finally {
        Pop-Location
    }
}
finally {
    try {
        if ($containerStarted) {
            docker rm --force --volumes $containerName
            if ($LASTEXITCODE -ne 0) {
                throw "Failed to remove temporary PostgreSQL container '$containerName'."
            }
        }
    }
    finally {
        foreach ($name in $environmentNames) {
            [Environment]::SetEnvironmentVariable($name, $originalEnvironment[$name], 'Process')
        }
    }
}
