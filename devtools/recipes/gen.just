# Generate route tree from config
[group("codegen")]
routegen:
  @go run ./devtools/codegen/routegen

# Generate custom error kinds from config
[group("codegen")]
errorgen:
  @go run ./devtools/codegen/errorgen
