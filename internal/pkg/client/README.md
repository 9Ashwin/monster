## Client conventions

- Each client contains at least the following files:
  - client.go: interface definition, New, Functions
  - doc.go: package documentation
  - helper.go: similar to a util.go file
  - model.go: model definitions
  - options.go: command-line options, must satisfy the IOptions interface
- client.go: 
  - GetClient: returns the global impl instance
  - Use sync.Once so it is instantiated only once
