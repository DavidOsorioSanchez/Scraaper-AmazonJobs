# estoy tonteando con los Makefiles, quiero apreder mejor de esto

build:
	@go build -o ./tmp/main.exe ./cmd

test:
	@go test -v ./...

run: build
	@./tmp/main.exe
# clean:
# 	rm -rf $(BUILD_DIR)



help:
	@echo "Comandos disponibles:"
	@echo "  build  	  - Compila el proyecto"
	@echo "  run    	  - Ejecuta el proyecto"
	@echo "  test   	  - Ejecuta tests"
	@echo "  migrate  	  - Ejecuta migrations con el nombre especificado"
	@echo "  migrate-up   - Ejecuta migrations up"
	@echo "  migrate-down - Ejecuta migrations down"
# 	@echo "  clean  - Borra los archivos compilados"

