# discoverytest

Package `discoverytest` provides black-box contract validation helpers for
`discovery.Instancer` implementations.

## Usage

```go
if err := discoverytest.TestInstancer(t.Context(), instancer); err != nil {
	t.Errorf("TestInstancer() = %v, want nil", err)
}
```
