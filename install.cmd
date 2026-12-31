cd /d D:\constructing_projects\faustlsp

set "MSYSTEM=UCRT64"
set "PATH=D:\program\go\bin;D:\program\msys64\ucrt64\bin;D:\program\msys64\usr\bin;%PATH%"

go env -w GOARCH=amd64
go env -w CGO_ENABLED=1

go env GOARCH GOHOSTARCH GOTOOLDIR
go clean -cache
go build
go install