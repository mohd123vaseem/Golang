
### **What exactly is Go Runtime?**

Go Runtime is a collection of built-in libraries and system components that execute alongside your Go application and manage important operations.

For example, it handles:

| Responsibility | What it does |
|:---|:---|
| **Goroutine Scheduling** | Decides which goroutine gets to execute on which OS thread. |
| **Memory Management** | Allocates memory and manages garbage collection. |
| **Garbage Collection (GC)** | Automatically identifies and cleans up unreachable objects. |
| **Channel Management** | Handles communication and synchronization between goroutines. |
| **Stack Management** | Manages goroutine stacks, allowing them to grow when needed. |
| **Synchronization** | Provides internal support for locks and other synchronization primitives. |

# Go Runtime is not a separate server or application that you need to install and run.It is packaged into your compiled Go executable and works behind the scenes.


# OS Threads vs. Goroutines

| Feature                  | OS Threads (C++, Java, etc.)                                      | Goroutines (Go)                                                   |
|--------------------------|-------------------------------------------------------------------|-------------------------------------------------------------------|
| **Managed By**           | OS Kernel manages creation, scheduling, execution, and termination. | Go Runtime Scheduler manages goroutines in user space.             |
| **Execution Unit**       | Native execution unit scheduled directly by the OS kernel.        | Lightweight execution unit scheduled by the Go runtime onto OS threads. |
| **Initial Stack Size**   | Typically 1–8 MB, depending on OS and configuration.              | Starts small (~2 KB) and grows or shrinks dynamically.            |
| **Memory Overhead**      | Higher due to larger stacks and kernel-managed resources.         | Lower, allowing many goroutines to coexist.                        |
| **Scalability**          | Thousands; large numbers increase memory and scheduling overhead. | Hundreds of thousands or millions, depending on workload and resources. |
| **Context Switching**    | OS-level switching involving kernel scheduling and state restoration. | Usually cheaper; handled by the Go runtime in user space.       |
| **Creation & Termination** | Relatively expensive; requires OS-managed thread resources.     | Relatively inexpensive; managed by the Go runtime.                 |
| **Scheduling Model**     | OS-driven, generally preemptive scheduling.                       | M:N scheduling: many goroutines (G) multiplexed over OS threads (M), coordinated by processors (P). |
| **Blocking Operations**  | A blocking system call blocks the OS thread.                      | Runtime can park a goroutine and schedule another; some system calls still occupy OS threads. |
| **Parallelism**          | Multiple threads can execute simultaneously across CPU cores.     | Multiple goroutines can execute simultaneously across OS threads and CPU cores. |
| **Communication**        | Shared memory protected by mutexes, locks, semaphores, and condition variables. | Primarily channels; shared memory and mutexes are also supported. |
| **Synchronization**      | OS-supported mutexes, condition variables, and semaphores.        | `sync.Mutex`, `sync.RWMutex`, `sync.WaitGroup`, and channels.     |
| **Thread Identity**      | Each thread has an OS-level Thread ID (TID).                      | No officially supported, programmer-accessible Goroutine ID.     |
| **Best Suited For**      | Native applications and workloads requiring direct OS-thread control. | Highly concurrent applications, network servers, distributed systems, and I/O-heavy workloads. |

---

## Go M:N Scheduling Model (GMP)

| Component              | Meaning             | Responsibility                                      |
|------------------------|---------------------|-----------------------------------------------------|
| **G (Goroutine)**      | Goroutine           | Represents a unit of work with its execution state and stack. |
| **M (Machine)**        | OS Thread           | Actual operating system thread that executes goroutines. |
| **P (Processor)**      | Logical Processor   | Provides resources and scheduling context required to execute Go code. |


# Multiple goroutines can share a single OS thread and make progress concurrently.

Think of goroutines as lightweight workers managed by a supervisor (Go Runtime), who assigns them to a smaller number of actual workers (OS threads). When one goroutine which was aggined a OS thread waits for something (like network I/O), the GO runtime can schedule another goroutine on the available thread.

But there's one important distinction:
- Concurrent: Multiple goroutines take turns executing on the same OS thread.
- Parallel: Multiple goroutines actually execute simultaneously on different OS threads (typically across different CPU cores).
# Remember: One OS thread can execute only one goroutine at a time. Multiple goroutines share that thread through scheduling, not simultaneous execution.

### DAIGRAM

             YOUR GO APPLICATION
       (Functions, Business Logic, APIs)
                     |
                     |
                     v
                GO RUNTIME
          +-----------------------+
          | Goroutine Scheduler   |
          | Memory Management     |
          | Garbage Collector    |
          | Channel Management   |
          +-----------------------+
                     |
                     |
                     v
              OPERATING SYSTEM
          +-----------------------+
          | OS Threads             |
          | CPU                    |
          | Memory                 |
          | System Calls           |
          +-----------------------+