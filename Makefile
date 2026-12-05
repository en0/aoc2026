# Usage: make <target> DAY=dayNN
# test and watch-tests run every day when DAY is not set.

.PHONY: test watch-tests run new-day stub-inputs

PKG := $(if $(DAY),./$(DAY),./day...)

define require_day
	@test -n "$(DAY)" || { echo "usage: make $@ DAY=dayNN" >&2; exit 2; }
endef

define require_existing_day
	$(require_day)
	@test -d "$(DAY)" || { echo "$(DAY) does not exist; run: make new-day DAY=$(DAY)" >&2; exit 1; }
endef

test:
	$(if $(DAY),$(require_existing_day))
	go test $(PKG)

# entr -d exits 2 when a new file appears; restart it to pick that file up.
# Any other exit is a real error, so stop instead of spinning.
watch-tests:
	$(if $(DAY),$(require_existing_day))
	@while true; do \
		find . -name '*.go' -o -name '*.txt' | entr -cd go test $(PKG); \
		rc=$$?; [ $$rc -eq 2 ] || exit $$rc; \
	done

run:
	$(require_existing_day)
	go run ./$(DAY)

new-day:
	$(require_day)
	@test ! -e "$(DAY)" || { echo "$(DAY) already exists" >&2; exit 1; }
	cp -r .skel $(DAY)

# Create an empty puzzle.txt in each day that lacks one, so a fresh clone
# compiles. Existing inputs are left alone. Replace the stubs with real input.
stub-inputs:
	@for d in day*/; do \
		f="$${d}puzzle.txt"; \
		[ -e "$$f" ] || { : > "$$f" && echo "created $$f"; }; \
	done
