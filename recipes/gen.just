# Generate route tree from config
[group("codegen")]
routegen:
  @go run ./codegen/routegen

# Generate custom error kinds from config
[group("codegen")]
errorgen:
  @go run ./codegen/errorgen
