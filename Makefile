.PHONY: codegen
codegen:
	@docker run --rm \
	--volume "${PWD}":/workspace \
	--volume "${PWD}/api":/workspace/api \
	--workdir /workspace \
	bufbuild/buf:1.63.0 generate --verbose

.PHONY: lint
lint:
	@docker run --rm \
	--volume "${PWD}":/workspace \
	--volume "${PWD}/api":/workspace/api \
	--workdir /workspace \
	bufbuild/buf:1.63.0 lint --verbose