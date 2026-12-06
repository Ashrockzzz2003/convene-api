# Services

The business logic is encapsulated in here. In-case there is no business logic 
involved then the service layer simply acts as a proxy layer for the data 
repository.

The service layer can be exposed to the outside world in different ways. This 
can come either as `http`,  `grpc` or direct calls. Services can be used by 
API and workers alike.
