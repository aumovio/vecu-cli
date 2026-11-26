.PHONY: all package clean build build-cross deploy api-mock api api-codegen
all: build

LDFLAGS     := -w -s  # remove debug information from the generated binaries

GIT_COMMIT = $(shell git rev-parse HEAD)
GIT_SHA    = $(shell git rev-parse --short HEAD)
GIT_TAG    = $(shell git describe --tags --abbrev=0 --exact-match 2>/dev/null)

OAPI_SPEC_DIR = oapi_config
OAPI_CODEGEN  = go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.5.0

ifneq ($(GIT_TAG),)
# Stript the "v" prefix of the version,
# see https://www.gnu.org/savannah-checkouts/gnu/make/manual/html_node/Substitution-Refs.html
	VERSION = $(GIT_TAG:v%=%)
else
	VERSION = unreleased-$(GIT_SHA)
endif
LDFLAGS += -X github.com/aumovio/vecu-cli/cmd.version=${VERSION}

build: api-codegen
# CGO_ENABLED=0 ensures that go will build a static binary
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/vecu

build-cross: api-codegen
# CGO_ENABLED=0 ensures that go will build a static binary
	CGO_ENABLED=0 gox -osarch "linux/amd64 linux/arm64 windows/amd64" -ldflags '$(LDFLAGS)' -output "bin/{{.OS}}_{{.Arch}}/vecu"
	cd bin && \
    VERSION="$$(./linux_amd64/vecu version --client | cut -d':' -f2 | xargs)" && \
    zip -r "vecu-cli-$${VERSION}.zip" linux_amd64 linux_arm64 windows_amd64

package: build-cross
	cd distribution/vhpc-tools_linux && ./build_package.sh
	cd distribution/vhpc-tools_linux_arm64 && ./build_package.sh
	cd distribution/vhpc-tools_windows && ./build_package.sh

check: api-codegen
	CGO_ENABLED=0 golangci-lint run ./...

api-mock:
	mockery

api-codegen:
	$(OAPI_CODEGEN) -config api_cfg_state.yaml $(OAPI_SPEC_DIR)/state.yaml
	$(OAPI_CODEGEN) -config api_cfg_vecu_schema.yaml $(OAPI_SPEC_DIR)/vecu-schema.yaml
	$(OAPI_CODEGEN) -config api_cfg_vm_schema.yaml $(OAPI_SPEC_DIR)/vm-schema.yaml
	$(OAPI_CODEGEN) -config api_cfg_main.yaml $(OAPI_SPEC_DIR)/vecu-creator-api.yaml
	$(OAPI_CODEGEN) -config api_cfg_config_schema.yaml $(OAPI_SPEC_DIR)/config-schema.yaml

api: api-codegen api-mock

deploy-staging:
	cd distribution/vhpc-tools_linux && ./deploy_package_staging.sh
	cd distribution/vhpc-tools_linux_arm64 && ./deploy_package_staging.sh
	cd distribution/vhpc-tools_windows && ./deploy_package_staging.sh

deploy:
	cd distribution/vhpc-tools_linux && ./deploy_package.sh
	cd distribution/vhpc-tools_linux_arm64 && ./deploy_package.sh
	cd distribution/vhpc-tools_windows && ./deploy_package.sh

install-linux:
	mkdir -p $(HOME)/.local/bin/
	install -m 755 bin/vecu $(HOME)/.local/bin/
	@grep -qxF 'source <(~/.local/bin/vecu completion bash)' ~/.bashrc || \
		echo 'if [ -f /etc/bash_completion ]; then' >> ~/.bashrc && \
		echo '  source <(~/.local/bin/vecu completion bash)' >> ~/.bashrc && \
		echo 'fi' >> ~/.bashrc
	@echo "✅ vecu installed and completion setup added to ~/.bashrc"

clean:
	rm -rf bin
	rm -f internal/api/*.gen.go
	rm -rf distribution/vhpc-tools_linux/vecu-tools
	rm -rf distribution/vhpc-tools_linux/temp
	rm -rf distribution/vhpc-tools_linux_arm64/vecu-tools
	rm -rf distribution/vhpc-tools_linux_arm64/temp
	rm -rf distribution/vhpc-tools_windows/vecu-tools
	rm -rf distribution/vhpc-tools_windows/temp
