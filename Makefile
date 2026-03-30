.PHONY : %

build-all : build-linux build-windows build-macos

build-linux :
	cd src && env GOOS=linux GOARCH=amd64 go build -o ../build/log2histogram-linux-amd64 log2histogram.go

build-windows :
	cd src && env GOOS=windows GOARCH=amd64 go build -o ../build/log2histogram-windows-amd64.exe log2histogram.go

build-macos :
	cd src && env GOOS=darwin GOARCH=amd64 go build -o ../build/log2histogram-macos-amd64 log2histogram.go
