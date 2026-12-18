GO                    ?= go
CUE                   ?= cue
GOCI                  ?= golangci-lint
GOFMT                 ?= $(GO)fmt

.PHONY: checkformat
checkformat:
	@echo ">> Check Go code format"
	! $(GOFMT) -d $$(find . -name '*.go' -not -path "./ui/*" -print) | grep '^'

.PHONY: checkunused
checkunused:
	@echo ">> Check for unused/missing packages in go.mod"
	$(GO) mod tidy
	@git diff --exit-code -- go.sum go.mod

.PHONY: checkstyle
checkstyle:
	@echo ">> Check Go code style"
	$(GOCI) run --timeout 5m

.PHONY: go-test
go-test:
	@echo ">> Run all go tests"
	$(GO) test -count=1 -v ./...

.PHONY: cue-eval
cue-eval:
	@echo ">> Validate CUE schemas"
	cd cue && $(CUE) eval ./...

.PHONY: cue-gen
cue-gen:
	@echo ">> Generate CUE definitions from golang datamodel"
	# CUE probes Go outside the module, so put the selected toolchain on PATH.
	# Omit unmarshallers to generate structured schemas; patches retain
	# validation that cannot be inferred from Go types.
	@set -e; export PATH="$$($(GO) env GOROOT)/bin:$$PATH"; \
	$(CUE) get go --omit='*.*.Unmarshal*' github.com/perses/spec/go/...
	cp -r cue.mod/gen/github.com/perses/spec/go/* cue/ && rm -r cue.mod/gen
	# Tabs must be present in input, rather than supplied by the generated schema.
	sed -i '/^#TabLayoutSpec: {/,/^}/ s/^\([[:space:]]*tabs\):/\1!:/' cue/dashboard/layout_go_gen.cue
	$(CUE) fmt cue/dashboard/layout_go_gen.cue
	@test "$$(grep -c '^[[:space:]]*tabs!:' cue/dashboard/layout_go_gen.cue)" -eq 1
	# Generated imports must point to the corresponding CUE packages, not Go packages.
	find cue/ -name "*.cue" -exec sed -i 's/\"github.com\/perses\/spec\/go/\"github.com\/perses\/spec\/cue/g' {} \;

.PHONY: cue-test
cue-test:
	@echo ">> Run the unit tests for CUE schemas"
	# These tests are skipped without the CUE CLI: fail rather than pass without testing anything.
	@command -v cue >/dev/null || { echo "cue is required to test the CUE schemas"; exit 1; }
	# The schemas are read by the cue command, so Go cannot tell when a cached result is stale.
	$(GO) test -count=1 ./scripts/test-cue
