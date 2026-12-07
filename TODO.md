December 8th:

We will use error groups inside the main() function that will wait for bother the scheduler and workers to clean up gracefully.

- Need to add a few more things to the worker side. (1) Update the job to running when kicking off the job and (2) Update to success or failed when complete
- We need a main run() function for the worker pool
- Update the main() to use an error group that calls bother scheduler and worker run() methods
