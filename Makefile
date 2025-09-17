#Make file for WebsiteCache

CONTROLLER_GEN = ./bin/controller-gen

# Default target: generate code
generate: $(CONTROLLER_GEN)
	$(CONTROLLER_GEN) object paths=./...

# Install controller-gen into ./bin if missing
$(CONTROLLER_GEN):
	mkdir -p ./bin
	GOBIN=$(PWD)/bin go install sigs.k8s.io/controller-tools/cmd/controller-gen@v0.12.0


