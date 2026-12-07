include .env
export $(shell sed 's/=.*//' .env)

VAL := $(shell printf "%02d" $(DAY))

new:
	@status=$$(curl -s -o /tmp/aoc_input.txt -w "%{http_code}" 'https://adventofcode.com/$(YEAR)/day/$(DAY)/input' -H 'Cookie: session=$(SESSION_ID)'); \
	if [ "$$status" = "200" ]; then \
		mkdir -p day$(VAL); \
		cp template/day_test.go day$(VAL)/day$(VAL)_test.go; \
		sed 's/INPUTFILEPATH/.\/input.txt/g' template/day.go > day$(VAL)/day$(VAL).go; \
		mv /tmp/aoc_input.txt day$(VAL)/input.txt; \
		echo "Created day$(VAL)"; \
	else \
		rm -f /tmp/aoc_input.txt; \
		echo "Failed to fetch input (HTTP $$status). day$(VAL) not created."; \
		exit 1; \
	fi
