# Assignment 3 — Algorithms & Data Structures
## Sorting & Searching Algorithms

**Language:** Go (Golang)  
**Dataset:** `[98, 83, 50, 62, 47, 89, 59, 26, 94, 35]`  
**Primary Target (T1):** 83  
**Secondary Target (T2):** 47

---

## 📊 Complexity Summary Table

| Task | Algorithm | Best Case | Average Case | Worst Case | Space |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **A1** | Heap Sort | $O(N \log N)$ | $O(N \log N)$ | $O(N \log N)$ | $O(1)$ |
| **A2** | Quick Sort | $O(N \log N)$ | $O(N \log N)$ | $O(N^2)$ | $O(\log N)$ |
| **A3** | Merge Sort | $O(N \log N)$ | $O(N \log N)$ | $O(N \log N)$ | $O(N)$ |
| **B1** | Binary Search | $O(1)$ | $O(\log N)$ | $O(\log N)$ | $O(1)$ |
| **B2** | Linear Search | $O(1)$ | $O(N)$ | $O(N)$ | $O(1)$ |
| **B3** | D&C Min/Max | $O(N)$ | $O(N)$ | $O(N)$ | $O(\log N)$ |

---

## Section A: Sorting Algorithms

---

### A1: Heap Sort
**Scenario:** *"Managing a CPU task scheduler where tasks have different priority levels."*

#### Why Heap Sort Fits This Scenario
A CPU task scheduler needs to constantly pick the highest-priority task. A Max-Heap gives us the maximum element at the root in $O(1)$ and lets us extract it in $O(\log N)$, which is perfect for a priority queue. The scheduler can insert new tasks and always grab the most urgent one efficiently.

#### Step-by-Step: Build Max-Heap

We start from the last non-leaf node (index $\lfloor N/2 \rfloor - 1 = 4$) and call `maxHeapify` going upward to the root.

**Original array:**
```
Index:  0    1    2    3    4    5    6    7    8    9
Value: [98,  83,  50,  62,  47,  89,  59,  26,  94,  35]
```

**Step 1 — heapify(4), node = 47:**
- Left child: index 9, value 35
- No right child
- 47 > 35 → no swap needed
```
[98, 83, 50, 62, 47, 89, 59, 26, 94, 35]  (no change)
```

**Step 2 — heapify(3), node = 62:**
- Left child: index 7, value 26
- Right child: index 8, value 94
- Largest child = 94 at index 8
- 62 < 94 → **swap(3, 8)**
```
[98, 83, 50, 94, 47, 89, 59, 26, 62, 35]
                ^^                  ^^
```
- Recurse on index 8: it is a leaf → done

**Step 3 — heapify(2), node = 50:**
- Left child: index 5, value 89
- Right child: index 6, value 59
- Largest child = 89 at index 5
- 50 < 89 → **swap(2, 5)**
```
[98, 83, 89, 94, 47, 50, 59, 26, 62, 35]
         ^^              ^^
```
- Recurse on index 5: it is a leaf → done

**Step 4 — heapify(1), node = 83:**
- Left child: index 3, value 94
- Right child: index 4, value 47
- Largest child = 94 at index 3
- 83 < 94 → **swap(1, 3)**
```
[98, 94, 89, 83, 47, 50, 59, 26, 62, 35]
     ^^      ^^
```
- Recurse on index 3 (value 83):
  - Left child: index 7, value 26
  - Right child: index 8, value 62
  - 83 > 26 and 83 > 62 → no swap → done

**Step 5 — heapify(0), node = 98:**
- Left child: index 1, value 94
- Right child: index 2, value 89
- 98 > 94 and 98 > 89 → no swap → done
```
[98, 94, 89, 83, 47, 50, 59, 26, 62, 35]  (no change)
```

#### ✅ Final Max-Heap:
```
[98, 94, 89, 83, 47, 50, 59, 26, 62, 35]
```
```
              98
            /    \
          94      89
         /  \    /  \
       83   47  50   59
      / \   /
    26  62 35
```

#### Extract-Max Operation

1. **Max = 98** (the root)
2. Swap root with last element: swap(0, 9) → `[35, 94, 89, 83, 47, 50, 59, 26, 62 | 98]`
3. Reduce heap size to 9
4. Heapify the new root (35) downward:
   - 35 < 94 → swap(0,1) → `[94, 35, 89, 83, 47, 50, 59, 26, 62]`
   - 35 < 83 → swap(1,3) → `[94, 83, 89, 35, 47, 50, 59, 26, 62]`
   - 35 < 62 → swap(3,8) → `[94, 83, 89, 62, 47, 50, 59, 26, 35]`
   - Index 8 is a leaf → done

**After extract-max:**
```
Extracted: 98
Remaining heap: [94, 83, 89, 62, 47, 50, 59, 26, 35]
```

#### Efficiency Analysis
| Case | Time | Space |
| :--- | :--- | :--- |
| Best | $O(N \log N)$ | $O(1)$ |
| Average | $O(N \log N)$ | $O(1)$ |
| Worst | $O(N \log N)$ | $O(1)$ |

Building the heap takes $O(N)$. Each of the $N$ extract operations takes $O(\log N)$, giving total $O(N \log N)$. Space is $O(1)$ because sorting is done in-place.

---

### A2: Quick Sort
**Scenario:** *"A high-frequency trading platform needs to sort stock prices in microseconds."*

#### Why Quick Sort Fits This Scenario
High-frequency trading needs extremely fast sorting. Quick Sort has the best average-case performance among comparison-based sorts because of excellent cache locality and low constant factors. Its in-place nature ($O(\log N)$ stack space) means no extra memory allocation overhead, which matters when every microsecond counts.

#### Step-by-Step: Lomuto Partitioning

**Original array:**
```
[98, 83, 50, 62, 47, 89, 59, 26, 94, 35]
 ^pivot = 98
```
**Pivot = arr[0] = 98** (first element)

Using Lomuto scheme: we move pivot to the end first, then partition.

**After moving pivot to end:** swap(0, 9)
```
[35, 83, 50, 62, 47, 89, 59, 26, 94, 98]
                                       ^pivot
```

Now scan with `j` from index 0 to 8, `i = -1`:

| j | arr[j] | arr[j] ≤ 98? | Action | i | Array State |
|---|--------|-------------|--------|---|-------------|
| 0 | 35 | Yes | i=0, swap(0,0) | 0 | `[35, 83, 50, 62, 47, 89, 59, 26, 94, 98]` |
| 1 | 83 | Yes | i=1, swap(1,1) | 1 | `[35, 83, 50, 62, 47, 89, 59, 26, 94, 98]` |
| 2 | 50 | Yes | i=2, swap(2,2) | 2 | `[35, 83, 50, 62, 47, 89, 59, 26, 94, 98]` |
| 3 | 62 | Yes | i=3, swap(3,3) | 3 | `[35, 83, 50, 62, 47, 89, 59, 26, 94, 98]` |
| 4 | 47 | Yes | i=4, swap(4,4) | 4 | `[35, 83, 50, 62, 47, 89, 59, 26, 94, 98]` |
| 5 | 89 | Yes | i=5, swap(5,5) | 5 | `[35, 83, 50, 62, 47, 89, 59, 26, 94, 98]` |
| 6 | 59 | Yes | i=6, swap(6,6) | 6 | `[35, 83, 50, 62, 47, 89, 59, 26, 94, 98]` |
| 7 | 26 | Yes | i=7, swap(7,7) | 7 | `[35, 83, 50, 62, 47, 89, 59, 26, 94, 98]` |
| 8 | 94 | Yes | i=8, swap(8,8) | 8 | `[35, 83, 50, 62, 47, 89, 59, 26, 94, 98]` |

**Final step:** Place pivot at i+1 = 9, swap(9, 9) → no change:
```
[35, 83, 50, 62, 47, 89, 59, 26, 94,  98]
 <---------- all ≤ 98 ------------>   ^pivot
                                    index 9
```

**Result:**
- Pivot **98** is placed at index 9 (its correct sorted position)
- Left partition: `[35, 83, 50, 62, 47, 89, 59, 26, 94]` — all ≤ 98 ✓
- Right partition: `[]` — empty

> **Note:** Since 98 is the maximum element in the dataset, the pivot ends up at the very end with all elements on the left. This is actually a **degenerate case** that shows why Quick Sort can reach $O(N^2)$ in the worst case — when the pivot is always the largest (or smallest) element, the partition is completely unbalanced.

#### Second-Level Partition (for a better demonstration)

The recursion continues on the left sub-array `[35, 83, 50, 62, 47, 89, 59, 26, 94]` with pivot = 35:

**After moving pivot 35 to end:** swap(0, 8)
```
[94, 83, 50, 62, 47, 89, 59, 26, 35]
                                   ^pivot
```

| j | arr[j] | arr[j] ≤ 35? | Action | i | Array State |
|---|--------|-------------|--------|---|-------------|
| 0 | 94 | No | skip | -1 | `[94, 83, 50, 62, 47, 89, 59, 26, 35]` |
| 1 | 83 | No | skip | -1 | `[94, 83, 50, 62, 47, 89, 59, 26, 35]` |
| 2 | 50 | No | skip | -1 | `[94, 83, 50, 62, 47, 89, 59, 26, 35]` |
| 3 | 62 | No | skip | -1 | `[94, 83, 50, 62, 47, 89, 59, 26, 35]` |
| 4 | 47 | No | skip | -1 | `[94, 83, 50, 62, 47, 89, 59, 26, 35]` |
| 5 | 89 | No | skip | -1 | `[94, 83, 50, 62, 47, 89, 59, 26, 35]` |
| 6 | 59 | No | skip | -1 | `[94, 83, 50, 62, 47, 89, 59, 26, 35]` |
| 7 | 26 | Yes | i=0, **swap(0,7)** | 0 | `[26, 83, 50, 62, 47, 89, 59, 94, 35]` |

**Final step:** swap(i+1, high) = **swap(1, 8)**:
```
[26,  35,  83, 50, 62, 47, 89, 59, 94]
 <=35 ^    <------- > 35 ------------>
    pivot
   index 1
```

Here we see actual meaningful swaps: 94 ↔ 26 (step j=7) and 83 ↔ 35 (final placement). Pivot 35 lands at index 1. Left: `[26]`, Right: `[83, 50, 62, 47, 89, 59, 94]`.

#### Efficiency Analysis
| Case | Time | Space |
| :--- | :--- | :--- |
| Best | $O(N \log N)$ | $O(\log N)$ |
| Average | $O(N \log N)$ | $O(\log N)$ |
| Worst | $O(N^2)$ | $O(N)$ |

Worst case happens when the pivot is always the smallest or largest element (as we saw with pivot = 98). Average case is $O(N \log N)$ because the pivot tends to split the array roughly in half.

---

### A3: Merge Sort (Divide & Conquer)
**Scenario:** *"Merging huge logs from two different servers into one chronological file."*

#### Why Merge Sort Fits This Scenario
Server logs are often already partially sorted (each server's logs are chronological). Merge Sort is stable and guarantees $O(N \log N)$ time regardless of input, making it reliable for production systems. The merge step naturally handles combining two sorted sequences, which is exactly what we need when merging logs from two servers.

#### Recursion Tree (Divide Phase)

```
                     [98, 83, 50, 62, 47, 89, 59, 26, 94, 35]
                    /                                          \
          [98, 83, 50, 62, 47]                       [89, 59, 26, 94, 35]
          /                \                          /                \
     [98, 83, 50]       [62, 47]              [89, 59, 26]          [94, 35]
     /        \          /    \                /        \             /    \
  [98, 83]   [50]     [62]  [47]         [89, 59]    [26]         [94]  [35]
  /    \                                  /    \
[98]  [83]                             [89]  [59]
```

Each level divides every sub-array in half until we reach single elements (base case).

#### Merge Phase (building back up)

Working bottom-up:
- `[98],[83]` → merge → `[83, 98]`
- `[83,98],[50]` → merge → `[50, 83, 98]`
- `[62],[47]` → merge → `[47, 62]`
- Left half merged: `[50,83,98]` + `[47,62]` → `[47, 50, 62, 83, 98]`
- `[89],[59]` → merge → `[59, 89]`
- `[59,89],[26]` → merge → `[26, 59, 89]`
- `[94],[35]` → merge → `[35, 94]`
- Right half merged: `[26,59,89]` + `[35,94]` → `[26, 35, 59, 89, 94]`

#### Final Merge — Two Sorted Sub-Arrays with Pointer Movements

```
Left  (sorted): [47, 50, 62, 83, 98]    pointer i
Right (sorted): [26, 35, 59, 89, 94]    pointer j
```

| Step | i | L[i] | j | R[j] | Compare | Take | Result so far |
|------|---|------|---|------|---------|------|--------------|
| 1 | 0 | 47 | 0 | 26 | 47 vs 26 | **26** ← R | `[26]` |
| 2 | 0 | 47 | 1 | 35 | 47 vs 35 | **35** ← R | `[26, 35]` |
| 3 | 0 | 47 | 2 | 59 | 47 vs 59 | **47** ← L | `[26, 35, 47]` |
| 4 | 1 | 50 | 2 | 59 | 50 vs 59 | **50** ← L | `[26, 35, 47, 50]` |
| 5 | 2 | 62 | 2 | 59 | 62 vs 59 | **59** ← R | `[26, 35, 47, 50, 59]` |
| 6 | 2 | 62 | 3 | 89 | 62 vs 89 | **62** ← L | `[26, 35, 47, 50, 59, 62]` |
| 7 | 3 | 83 | 3 | 89 | 83 vs 89 | **83** ← L | `[26, 35, 47, 50, 59, 62, 83]` |
| 8 | 4 | 98 | 3 | 89 | 98 vs 89 | **89** ← R | `[26, 35, 47, 50, 59, 62, 83, 89]` |
| 9 | 4 | 98 | 4 | 94 | 98 vs 94 | **94** ← R | `[26, 35, 47, 50, 59, 62, 83, 89, 94]` |
| 10 | 4 | 98 | — | done | — | **98** ← L | `[26, 35, 47, 50, 59, 62, 83, 89, 94, 98]` |

**Final sorted array: `[26, 35, 47, 50, 59, 62, 83, 89, 94, 98]`** ✅

#### Efficiency Analysis
| Case | Time | Space |
| :--- | :--- | :--- |
| Best | $O(N \log N)$ | $O(N)$ |
| Average | $O(N \log N)$ | $O(N)$ |
| Worst | $O(N \log N)$ | $O(N)$ |

Time is always $O(N \log N)$ because we always divide in half ($\log N$ levels) and merge $N$ elements at each level. Space is $O(N)$ because we need temporary arrays during merging.

---

## Section B: Searching & Hashing

---

### B1: Binary Search
**Scenario:** *"Locating a user ID in a sorted database of 1 million registered users."*

#### Why Binary Search Fits This Scenario
With 1 million users, Linear Search would need up to 1,000,000 comparisons. Binary Search cuts the search space in half each time, so it needs at most $\lceil\log_2(1{,}000{,}000)\rceil = 20$ comparisons. This is the difference between milliseconds and seconds.

#### Sorted Dataset
```
Original: [98, 83, 50, 62, 47, 89, 59, 26, 94, 35]
Sorted:   [26, 35, 47, 50, 59, 62, 83, 89, 94, 98]
Index:      0   1   2   3   4   5   6   7   8   9
```

#### Trace: Binary Search for T2 = 47

| Step | Low | High | Mid | arr[Mid] | Comparison | Action |
|------|-----|------|-----|----------|------------|--------|
| 1 | 0 | 9 | 4 | 59 | 47 < 59 | Search left → High = 3 |
| 2 | 0 | 3 | 1 | 35 | 47 > 35 | Search right → Low = 2 |
| 3 | 2 | 3 | 2 | 47 | 47 == 47 | **FOUND at index 2!** |

**Result:** Target 47 found at index 2 in **3 comparisons**.

For $N = 10$, maximum comparisons = $\lceil\log_2(10)\rceil = 4$. We found it in just 3 steps.

#### Efficiency Analysis
| Case | Time | Space |
| :--- | :--- | :--- |
| Best | $O(1)$ (target is at the middle) | $O(1)$ |
| Average | $O(\log N)$ | $O(1)$ |
| Worst | $O(\log N)$ (target at the edge or not present) | $O(1)$ |

Each step eliminates half the remaining elements. The search space shrinks: 10 → 4 → 2 → found.

---

### B2: Linear Search
**Scenario:** *"Finding a specific file in an unsorted directory of 1,000 items."*

#### Why Linear Search Fits This Scenario
The directory is **unsorted**, so we cannot use Binary Search. Linear Search is the only option for unsorted data. It simply checks each item one by one until it finds a match. It is straightforward and works on any collection regardless of order.

#### Trace: Linear Search for T1 = 83

```
Dataset: [98, 83, 50, 62, 47, 89, 59, 26, 94, 35]
Target:  83
```

| Step | Index | arr[i] | Compare | Result |
|------|-------|--------|---------|--------|
| 1 | 0 | 98 | 98 ≠ 83 | Continue |
| 2 | 1 | 83 | 83 == 83 | **FOUND!** |

**Result:** Target 83 found at index 1 in **2 comparisons**.

#### Efficiency Analysis
| Case | Time | Space |
| :--- | :--- | :--- |
| Best | $O(1)$ (found at first position) | $O(1)$ |
| Average | $O(N/2) = O(N)$ | $O(1)$ |
| Worst | $O(N)$ (found at last position or not found) | $O(1)$ |

**Average-case time complexity: $O(N)$**. On average, we check about half the elements before finding the target, which simplifies to $O(N)$ in Big-O notation. In our case, we got lucky — 83 was at index 1, giving us best-case performance.

---

### B3: Divide and Conquer — Finding Max and Min
**Scenario:** *"Finding both the Maximum and Minimum elements in a dataset simultaneously."*

#### Why D&C Fits This Scenario
A naive approach does $2(N-1)$ comparisons (one for min and one for max per element). The D&C approach reduces this to approximately $\frac{3N}{2} - 2$ comparisons by splitting the problem and combining sub-results more cleverly.

#### Step-by-Step D&C Trace

```
Dataset: [98, 83, 50, 62, 47, 89, 59, 26, 94, 35]
```

**Divide the array recursively:**
```
                    [98, 83, 50, 62, 47, 89, 59, 26, 94, 35]
                    /                                       \
        [98, 83, 50, 62, 47]                      [89, 59, 26, 94, 35]
```

**Left half: [98, 83, 50, 62, 47]**
```
          [98, 83, 50, 62, 47]
          /                  \
     [98, 83, 50]          [62, 47]
     /        \
  [98, 83]   [50]
```

| Subproblem | Base Case? | Result (min, max) |
|---|---|---|
| `[98, 83]` | Yes (2 elements): 83 < 98 | (83, 98) |
| `[50]` | Yes (1 element) | (50, 50) |
| Combine `[98,83,50]` | min(83,50)=50, max(98,50)=98 | **(50, 98)** |
| `[62, 47]` | Yes (2 elements): 47 < 62 | **(47, 62)** |
| Combine left half | min(50,47)=47, max(98,62)=98 | **(47, 98)** |

**Right half: [89, 59, 26, 94, 35]**
```
          [89, 59, 26, 94, 35]
          /                  \
     [89, 59, 26]          [94, 35]
     /        \
  [89, 59]   [26]
```

| Subproblem | Base Case? | Result (min, max) |
|---|---|---|
| `[89, 59]` | Yes (2 elements): 59 < 89 | (59, 89) |
| `[26]` | Yes (1 element) | (26, 26) |
| Combine `[89,59,26]` | min(59,26)=26, max(89,26)=89 | **(26, 89)** |
| `[94, 35]` | Yes (2 elements): 35 < 94 | **(35, 94)** |
| Combine right half | min(26,35)=26, max(89,94)=94 | **(26, 94)** |

**Final combination:**
```
Left half result:  (min=47, max=98)
Right half result: (min=26, max=94)

Final min = min(47, 26) = 26
Final max = max(98, 94) = 98
Range = 98 - 26 = 72
```