# Complete forecast grid

All times below are hypotheses in hours. Coupled curve source: verified. Four CPU workers;one H200 for CUDA.20% headroom(min2 GiB),256 MiB transport reserve,4-MiB verified chunks,assumed100 MiB/s input/output +5 ms/fetch +50-ms commit.

Native row/column phase share assumed 0.5. CPU clmul uses verified field-matched callbacks;cache interaction and complete phase compute share remain unmeasured. Portable-only/no-gain sensitivities retained. No GPU arithmetic gain assumed.

|s|Backend / family / CPU arithmetic|RAM GiB|Nominal cache GiB / format|Peak work GiB|No cache-response hours|Nominal hours|
|---|---|---|---|---|---|---|
|16|cpu / compact / portable|16|11.45 / native|20.00|3.93|3.56|
|16|cpu / compact / portable|24|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable|32|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable|48|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable|64|16.00 / native|20.00|3.93|3.48|
|16|cuda / compact / portable|16|11.45 / native|20.00|1.01|0.77|
|16|cuda / compact / portable|24|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable|32|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable|48|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable|64|16.00 / native|20.00|1.01|0.71|
|16|cuda / native / portable|16|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable|24|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable|32|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable|48|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable|64|0.00 / none|20.00|0.96|0.96|
|17|cpu / compact / clmul|16|11.42 / native|80.00|21.21|16.46|
|17|cpu / compact / clmul|24|17.82 / serialized|80.00|21.21|15.27|
|17|cpu / compact / clmul|32|24.22 / serialized|80.00|21.21|15.02|
|17|cpu / compact / clmul|48|37.02 / serialized|80.00|21.21|15.07|
|17|cpu / compact / clmul|64|49.82 / serialized|80.00|21.21|13.94|
|17|cuda / compact / portable|16|11.42 / serialized|80.00|7.58|6.59|
|17|cuda / compact / portable|24|17.82 / serialized|80.00|7.58|5.96|
|17|cuda / compact / portable|32|24.22 / serialized|80.00|7.58|5.77|
|17|cuda / compact / portable|48|37.02 / serialized|80.00|7.58|4.98|
|17|cuda / compact / portable|64|49.82 / serialized|80.00|7.58|4.51|
|17|cuda / native / portable|16|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable|24|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable|32|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable|48|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable|64|0.00 / none|128.00|6.64|6.64|
|18|cpu / compact / clmul|16|11.27 / serialized|384.00|89.74|75.50|
|18|cpu / compact / clmul|24|8.83 / serialized|384.00|89.74|75.53|
|18|cpu / compact / clmul|32|12.03 / serialized|384.00|89.74|75.57|
|18|cpu / compact / clmul|48|9.22 / serialized|384.00|89.74|75.44|
|18|cpu / compact / clmul|64|49.67 / serialized|384.00|89.74|72.01|
|18|cuda / compact / portable|16|11.27 / serialized|384.00|32.01|30.82|
|18|cuda / compact / portable|24|17.67 / serialized|384.00|32.01|30.15|
|18|cuda / compact / portable|32|24.07 / serialized|384.00|32.01|29.49|
|18|cuda / compact / portable|48|36.87 / serialized|384.00|32.01|28.36|
|18|cuda / compact / portable|64|49.67 / serialized|384.00|32.01|27.56|
|18|cuda / native / portable|16|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable|24|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable|32|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable|48|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable|64|0.00 / none|512.00|28.02|28.02|
