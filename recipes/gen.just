# Generate route tree from config
[group("codegen")]
route:
  @go run ./codegen/routegen

# Generate custom error kinds from config
[group("codegen")]
error:
  @go run ./codegen/errorgen
