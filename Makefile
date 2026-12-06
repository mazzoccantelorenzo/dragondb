ARGS = $(wordlist 2, $(words $(MAKECMDGOALS)), $(MAKECMDGOALS))

run:
	@go run ./main.go $(ARGS)  


