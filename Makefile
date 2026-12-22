COMMANDS := check check-go check-web check-release check-version build-web bump bump-major bump-extra
.PHONY: $(COMMANDS)
$(COMMANDS):
	bash dev $@
