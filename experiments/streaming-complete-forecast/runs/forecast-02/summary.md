# Complete forecast grid

All times below are hypotheses in hours. Four CPU workers;one H200 for CUDA.20% headroom(min2 GiB),256 MiB transport reserve,4-MiB verified chunks,assumed100 MiB/s input/output +5 ms/fetch +50-ms commit.

|s|Backend / family|RAM GiB|Nominal cache GiB / format|Peak work GiB|No cache-response hours|Nominal hours|
|---|---|---|---|---|---|---|
|16|cpu / compact|16|11.45 / native|20.00|3.93|1.92|
|16|cpu / compact|24|16.00 / native|20.00|3.93|1.16|
|16|cpu / compact|32|16.00 / native|20.00|3.93|1.16|
|16|cpu / compact|48|16.00 / native|20.00|3.93|1.16|
|16|cpu / compact|64|16.00 / native|20.00|3.93|1.16|
|16|cuda / compact|16|11.45 / native|20.00|1.01|0.44|
|16|cuda / compact|24|16.00 / native|20.00|1.01|0.32|
|16|cuda / compact|32|16.00 / native|20.00|1.01|0.32|
|16|cuda / compact|48|16.00 / native|20.00|1.01|0.32|
|16|cuda / compact|64|16.00 / native|20.00|1.01|0.32|
|16|cuda / native|16|0.00 / none|20.00|0.96|0.96|
|16|cuda / native|24|0.00 / none|20.00|0.96|0.96|
|16|cuda / native|32|0.00 / none|20.00|0.96|0.96|
|16|cuda / native|48|0.00 / none|20.00|0.96|0.96|
|16|cuda / native|64|0.00 / none|20.00|0.96|0.96|
|17|cpu / compact|16|11.42 / native|80.00|21.21|19.32|
|17|cpu / compact|24|17.82 / native|80.00|21.21|18.25|
|17|cpu / compact|32|24.22 / native|80.00|21.21|17.24|
|17|cpu / compact|48|37.02 / serialized|80.00|21.21|15.08|
|17|cpu / compact|64|49.82 / serialized|80.00|21.21|12.74|
|17|cuda / compact|16|11.42 / native|80.00|7.58|6.37|
|17|cuda / compact|24|17.82 / native|80.00|7.58|5.69|
|17|cuda / compact|32|24.22 / native|80.00|7.58|5.04|
|17|cuda / compact|48|37.02 / serialized|80.00|7.58|4.31|
|17|cuda / compact|64|49.82 / serialized|80.00|7.58|3.65|
|17|cuda / native|16|0.00 / none|128.00|6.64|6.64|
|17|cuda / native|24|0.00 / none|128.00|6.64|6.64|
|17|cuda / native|32|0.00 / none|128.00|6.64|6.64|
|17|cuda / native|48|0.00 / none|128.00|6.64|6.64|
|17|cuda / native|64|0.00 / none|128.00|6.64|6.64|
|18|cpu / compact|16|11.27 / native|384.00|89.74|87.76|
|18|cpu / compact|24|17.67 / native|384.00|89.74|86.64|
|18|cpu / compact|32|24.07 / native|384.00|89.74|85.51|
|18|cpu / compact|48|36.87 / native|384.00|89.74|83.27|
|18|cpu / compact|64|49.67 / native|384.00|89.74|81.02|
|18|cuda / compact|16|11.27 / native|384.00|32.01|30.75|
|18|cuda / compact|24|17.67 / native|384.00|32.01|30.03|
|18|cuda / compact|32|24.07 / native|384.00|32.01|29.31|
|18|cuda / compact|48|36.87 / native|384.00|32.01|27.88|
|18|cuda / compact|64|49.67 / native|384.00|32.01|26.44|
|18|cuda / native|16|0.00 / none|512.00|28.02|28.02|
|18|cuda / native|24|0.00 / none|512.00|28.02|28.02|
|18|cuda / native|32|0.00 / none|512.00|28.02|28.02|
|18|cuda / native|48|0.00 / none|512.00|28.02|28.02|
|18|cuda / native|64|0.00 / none|512.00|28.02|28.02|
