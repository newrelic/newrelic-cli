
#
# Makefile fragment for recipe actions
#
# Trust model: recipes.zip is fetched from S3, but its SHA-256 is read from the
# open-install-library GitHub Release for the same version, a different origin
# with different write credentials. Someone who can overwrite the zip on S3
# cannot also rewrite the hash. If the hash is missing or does not match, the
# build fails; there is no skip path.
#
# What this does not cover: the version pointer itself lives on S3. Someone who
# can write there can point it at an older, genuine release that has a hash, and
# the check still passes. It proves a zip belongs to the version it names, not
# that the version is the newest.
#
# The version is read from a pointer file on S3 and then used inside shell
# commands, so it is only accepted if it looks like a release tag (vX.Y.Z).
# Anything else is treated as "version unknown" and fails the build.
#
# The version is looked up once, the first time it is used. A plain
# `?= $(shell ...)` would repeat the lookup every time the variable is expanded
# (six times per build here), and if the pointer changed in between, the zip and
# the hash would be requested for different versions.
#
EMBEDDED_RECIPES_PATH         ?= internal/install/recipes/files
# Every download gets a connection timeout and an overall time limit per attempt, so a
# stalled connection fails the build instead of hanging it. The zip is about 0.6 MB.
RECIPE_CURL_OPTS              ?= --connect-timeout 10 --max-time 120 --retry 3
RECIPE_ARCHIVE_VERSION        ?= $(eval RECIPE_ARCHIVE_VERSION := $(shell curl -sLf $(RECIPE_CURL_OPTS) https://s3.us-east-1.amazonaws.com/nr-downloads-main/install/open-install-library/currentVersion.txt | tr -d '[:space:]' | grep -E '^v[0-9]+(\.[0-9]+){2}$$'))$(RECIPE_ARCHIVE_VERSION)
RECIPE_ARCHIVE_URL            ?= https://s3.us-east-1.amazonaws.com/nr-downloads-main/install/open-install-library/${RECIPE_ARCHIVE_VERSION}/recipes.zip
RECIPE_ARCHIVE_SHA256_URL     ?= https://github.com/newrelic/open-install-library/releases/download/${RECIPE_ARCHIVE_VERSION}/recipes.zip.sha256

recipes: recipes-clean recipes-fetch

recipes-fetch:
	@echo "=== $(PROJECT_NAME) === [ recipes-fetch    ]: fetching recipes $(RECIPE_ARCHIVE_VERSION)..."
	@if [ -z "$(RECIPE_ARCHIVE_VERSION)" ]; then \
		echo "=== $(PROJECT_NAME) === [ recipes-fetch    ]: ERROR: could not determine the recipes version (S3 currentVersion.txt is unreachable, empty, or not of the form vX.Y.Z)"; \
		exit 1; \
	fi
	@if ! curl -sSLf $(RECIPE_CURL_OPTS) -o ${EMBEDDED_RECIPES_PATH}/recipes.zip ${RECIPE_ARCHIVE_URL}; then \
		echo "=== $(PROJECT_NAME) === [ recipes-fetch    ]: ERROR: could not download ${RECIPE_ARCHIVE_URL}"; \
		rm -f ${EMBEDDED_RECIPES_PATH}/recipes.zip; \
		exit 1; \
	fi
	@echo "=== $(PROJECT_NAME) === [ recipes-fetch    ]: verifying recipes integrity against the GitHub Release hash..."
	@if ! curl -sSLf $(RECIPE_CURL_OPTS) -o ${EMBEDDED_RECIPES_PATH}/recipes.zip.sha256 ${RECIPE_ARCHIVE_SHA256_URL}; then \
		echo "=== $(PROJECT_NAME) === [ recipes-fetch    ]: ERROR: recipes.zip.sha256 not available at ${RECIPE_ARCHIVE_SHA256_URL}; refusing to embed unverified recipes"; \
		rm -f ${EMBEDDED_RECIPES_PATH}/recipes.zip ${EMBEDDED_RECIPES_PATH}/recipes.zip.sha256; \
		exit 1; \
	fi
	@EXPECTED=$$(awk '{print $$1}' ${EMBEDDED_RECIPES_PATH}/recipes.zip.sha256); \
	ACTUAL=$$(sha256sum ${EMBEDDED_RECIPES_PATH}/recipes.zip | awk '{print $$1}'); \
	if [ -z "$$EXPECTED" ] || [ "$$EXPECTED" != "$$ACTUAL" ]; then \
		echo "=== $(PROJECT_NAME) === [ recipes-fetch    ]: ERROR: SHA-256 mismatch for recipes.zip"; \
		echo "  expected: $$EXPECTED"; \
		echo "  actual  : $$ACTUAL"; \
		rm -f ${EMBEDDED_RECIPES_PATH}/recipes.zip ${EMBEDDED_RECIPES_PATH}/recipes.zip.sha256; \
		exit 1; \
	fi; \
	echo "=== $(PROJECT_NAME) === [ recipes-fetch    ]: SHA-256 verified: $$ACTUAL"; \
	rm -f ${EMBEDDED_RECIPES_PATH}/recipes.zip.sha256
	@echo "=== $(PROJECT_NAME) === [ recipes-fetch    ]: extracting recipes..."
	@unzip ${EMBEDDED_RECIPES_PATH}/recipes.zip -d ${EMBEDDED_RECIPES_PATH}

recipes-clean:
	@echo "=== $(PROJECT_NAME) === [ recipes-clean    ]: cleaning recipe files..."
	@find ${EMBEDDED_RECIPES_PATH} -mindepth 1 ! -regex '^${EMBEDDED_RECIPES_PATH}/.keep' -delete

.PHONY: recipes recipes-clean recipes-fetch
