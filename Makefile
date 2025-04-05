PREFIX_DARWIN = CGO_ENABLED=0 GOOS=darwin GOARCH=arm64
PREFIX_LINUX = CGO_ENABLED=0 GOOS=linux GOARCH=amd64

LDFLAG = -ldflags "-s -w"

all: clean client-darwin server-darwin test-darwin client-linux server-linux test-linux

linux: clean client-linux server-linux

clean:
	rm -f build/sic*

client-darwin:
	${PREFIX_DARWIN} go build ${LDFLAG} -o ./build/sic-client sic/cmd/client
server-darwin:
	${PREFIX_DARWIN} go build ${LDFLAG} -o ./build/sic-server sic/cmd/server
test-darwin:
	${PREFIX_DARWIN} go build ${LDFLAG} -o ./build/sic-test sic/cmd/test

client-linux:
	${PREFIX_LINUX} go build ${LDFLAG} -o ./build/sic-client-linux sic/cmd/client
server-linux:
	${PREFIX_LINUX} go build ${LDFLAG} -o ./build/sic-server-linux sic/cmd/server
test-linux:
	${PREFIX_LINUX} go build ${LDFLAG} -o ./build/sic-test-linux sic/cmd/test
