# Outline

Talk on instant snapshot testing in general and in Go.

- introduce snapshot testing through golden master files
    - example: HTTP endpoint with like, a object with 15 field, one is a subobject with 10 field. Painful test to write by hand! But you don't need to!
- introduce inline snapshot testing through autogold
    - The golden master can now be directly in your code!
    - same example as before, but with autogold inline
