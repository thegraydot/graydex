run:
	@go run cmd/graydex/main.go -v

clean:
	./scripts/build_clean.sh

install_golang_deps:
	@go get ./internal/graydex

update_golang_packages:
	@go get -u ./...; go mod tidy

format:
	@gofmt -l .

test:
	@go test -v ./internal/graydex

coverage:
	@go test -cover ./internal/graydex

build_linux:
	./scripts/build_linux.sh

build_windows:
	./scripts/build_windows.sh

build_darwin:
	./scripts/build_darwin.sh

release:
	./scripts/git_tag_and_release.sh
