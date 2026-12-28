# The Google File System (Ghemawat, Gobioff, Leung, SOSP 2003)

Paper: <https://pdos.csail.mit.edu/6.824/papers/gfs.pdf>. Read on 28 December 2026.

1. **Problem:** Google needed to store and process massive datasets across thousands of commodity machines. Traditional distributed file systems were not designed for frequent component failures, huge files, high-throughput workloads and concurrent append-heavy operations.

2. **Key idea:** GFS divides files into fixed-size 64 MB chunks, replicates each chunk across multiple Chunkservers (three replicas by default), and uses a single Master to manage metadata. Clients obtain chunk locations from the Master but transfer data directly to Chunkservers. Leases and a primary replica coordinate mutations.

3. **Trade-off:** A single Master simplifies metadata management and coordination, while keeping data transfers distributed. However, it introduces a potential metadata bottleneck and a critical availability dependency. Large chunks reduce metadata overhead but can create hotspots for frequently accessed small files.

4. **Failure case:** If a Chunkserver fails, its chunks become under-replicated. The Master detects the failure through missed heartbeats and restores the required replication factor by creating new replicas from surviving copies. Chunk version numbers also help identify stale replicas.

5. **Open question:** GFS uses at-least-once semantics for atomic record append, so a retry after an uncertain response can produce duplicate records. How can a distributed storage system provide exactly-once application-level effects without introducing expensive coordination or sacrificing availability?