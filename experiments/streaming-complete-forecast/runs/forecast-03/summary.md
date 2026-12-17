# Complete forecast grid

All times below are hypotheses in hours. Coupled curve source: wide. Four CPU workers;one H200 for CUDA.20% headroom(min2 GiB),256 MiB transport reserve,4-MiB verified chunks,assumed100 MiB/s input/output +5 ms/fetch +50-ms commit.

|s|Backend / family|RAM GiB|Nominal cache GiB / format|Peak work GiB|No cache-response hours|Nominal hours|
|---|---|---|---|---|---|---|
|16|cpu / compact|16|11.45 / native|20.00|3.93|3.56|
|16|cpu / compact|24|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact|32|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact|48|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact|64|16.00 / native|20.00|3.93|3.48|
|16|cuda / compact|16|11.45 / native|20.00|1.01|0.77|
|16|cuda / compact|24|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact|32|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact|48|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact|64|16.00 / native|20.00|1.01|0.71|
|16|cuda / native|16|0.00 / none|20.00|0.96|0.96|
|16|cuda / native|24|0.00 / none|20.00|0.96|0.96|
|16|cuda / native|32|0.00 / none|20.00|0.96|0.96|
|16|cuda / native|48|0.00 / none|20.00|0.96|0.96|
|16|cuda / native|64|0.00 / none|20.00|0.96|0.96|
|17|cpu / compact|16|11.42 / serialized|80.00|21.21|20.18|
|17|cpu / compact|24|17.82 / serialized|80.00|21.21|19.40|
|17|cpu / compact|32|24.22 / serialized|80.00|21.21|18.91|
|17|cpu / compact|48|37.02 / serialized|80.00|21.21|17.94|
|17|cpu / compact|64|49.82 / serialized|80.00|21.21|16.97|
|17|cuda / compact|16|11.42 / serialized|80.00|7.58|6.23|
|17|cuda / compact|24|17.82 / serialized|80.00|7.58|5.78|
|17|cuda / compact|32|24.22 / serialized|80.00|7.58|5.49|
|17|cuda / compact|48|37.02 / serialized|80.00|7.58|4.92|
|17|cuda / compact|64|49.82 / serialized|80.00|7.58|4.34|
|17|cuda / native|16|0.00 / none|128.00|6.64|6.64|
|17|cuda / native|24|0.00 / none|128.00|6.64|6.64|
|17|cuda / native|32|0.00 / none|128.00|6.64|6.64|
|17|cuda / native|48|0.00 / none|128.00|6.64|6.64|
|17|cuda / native|64|0.00 / none|128.00|6.64|6.64|
|18|cpu / compact|16|11.27 / serialized|384.00|89.74|89.72|
|18|cpu / compact|24|17.67 / serialized|384.00|89.74|89.68|
|18|cpu / compact|32|24.07 / serialized|384.00|89.74|89.65|
|18|cpu / compact|48|36.87 / serialized|384.00|89.74|88.10|
|18|cpu / compact|64|49.67 / serialized|384.00|89.74|84.15|
|18|cuda / compact|16|11.27 / serialized|384.00|32.01|28.82|
|18|cuda / compact|24|17.67 / serialized|384.00|32.01|28.77|
|18|cuda / compact|32|24.07 / serialized|384.00|32.01|28.72|
|18|cuda / compact|48|36.87 / serialized|384.00|32.01|27.82|
|18|cuda / compact|64|49.67 / serialized|384.00|32.01|25.61|
|18|cuda / native|16|0.00 / none|512.00|28.02|28.02|
|18|cuda / native|24|0.00 / none|512.00|28.02|28.02|
|18|cuda / native|32|0.00 / none|512.00|28.02|28.02|
|18|cuda / native|48|0.00 / none|512.00|28.02|28.02|
|18|cuda / native|64|0.00 / none|512.00|28.02|28.02|
