package task

// Tasks is the in-memory collection used to store tasks while the program runs.
// Its contents reset whenever the application stops.
var Tasks = make([]Task, 0)

// nextTaskID increases for every created task and is not based on the slice length,
// so removing a task later will not cause its ID to be reused.
var nextTaskID = 1
