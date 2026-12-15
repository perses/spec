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
	@for pkg in $$($(GO) list github.com/perses/spec/go/...); do \
		$(CUE) get go $$pkg; \
	done
	cp -r cue.mod/gen/github.com/perses/spec/go/* cue/ && rm -r cue.mod/gen
	find cue/ -name "*.cue" -exec sed -i 's/\"github.com\/perses\/spec\/go/\"github.com\/perses\/spec\/cue/g' {} \;

.PHONY: cue-test
cue-test:
	@echo ">> Run the unit tests for CUE schemas"
	$(GO) run ./scripts/test-cue/test-cue.go

# Release targets: see RELEASE.md. The configuration of the release tool is in scripts/release/config.go.
# They never push and never change anything on GitHub or npm.
remote ?= origin
ci     ?= false
commit ?= HEAD

.PHONY: release-bump
release-bump:
	@echo ">> Set version $(version) in the version files"
	$(GO) run ./scripts/release bump --version="$(version)"

.PHONY: verify-tag
verify-tag:
	@echo ">> Verify the release tag $(tag)"
	$(GO) run ./scripts/release verify-tag --tag="$(tag)" --remote="$(remote)" --signature="$(ci)"

.PHONY: npm-dist-tag
npm-dist-tag:
	@$(GO) run ./scripts/release npm-dist-tag --version="$(version)"

.PHONY: release-notes
release-notes:
	@$(GO) run ./scripts/release release-notes --version="$(version)" --commit="$(commit)"

.PHONY: tag
tag:
	$(GO) run ./scripts/release tag --version="$(version)" --remote="$(remote)"

.PHONY: check-cut
check-cut:
	@$(GO) run ./scripts/release check-cut --version="$(version)"

.PHONY: release-review
release-review:
	@$(GO) run ./scripts/release release-review --event="$(event)" --pr="$(pr)"
