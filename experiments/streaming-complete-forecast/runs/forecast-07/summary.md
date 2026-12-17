# Complete forecast grid

All times below are hypotheses in hours. Coupled curve source: verified. Four CPU workers;one H200 for CUDA.20% headroom(min2 GiB),256 MiB transport reserve,4-MiB verified chunks,assumed100 MiB/s input/output +5 ms/fetch +50-ms commit.

Native row/column phase share assumed 0.5. CPU clmul uses verified field-matched callbacks;cache interaction and complete phase compute share remain unmeasured. Portable-only/no-gain sensitivities retained. No GPU arithmetic gain assumed.

Taylor-only gain transfer fraction assumed 0.5. Native-file/s16/portable-CPU union costs excluded;packed alternatives and zero/full transfer sensitivities retained.

|s|Backend / family / CPU arithmetic / snapshot|RAM GiB|Nominal cache GiB / format|Peak work GiB|No cache-response hours|Nominal hours|
|---|---|---|---|---|---|---|
|16|cpu / compact / portable / packed|16|11.45 / native|20.00|3.93|3.56|
|16|cpu / compact / portable / packed|24|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable / packed|32|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable / packed|48|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable / packed|64|16.00 / native|20.00|3.93|3.48|
|16|cuda / compact / portable / packed|16|11.45 / native|20.00|1.01|0.77|
|16|cuda / compact / portable / packed|24|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable / packed|32|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable / packed|48|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable / packed|64|16.00 / native|20.00|1.01|0.71|
|16|cuda / native / portable / packed|16|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed|24|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed|32|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed|48|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed|64|0.00 / none|20.00|0.96|0.96|
|17|cpu / compact / clmul / union|16|11.42 / native|80.00|21.21|16.00|
|17|cpu / compact / clmul / union|24|17.82 / serialized|80.00|21.21|14.80|
|17|cpu / compact / clmul / union|32|24.22 / serialized|80.00|21.21|14.56|
|17|cpu / compact / clmul / union|48|37.02 / serialized|80.00|21.21|14.61|
|17|cpu / compact / clmul / union|64|49.82 / serialized|80.00|21.21|13.48|
|17|cuda / compact / clmul / union|16|11.42 / serialized|80.00|7.58|5.84|
|17|cuda / compact / clmul / union|24|17.82 / serialized|80.00|7.58|5.22|
|17|cuda / compact / clmul / union|32|24.22 / serialized|80.00|7.58|5.03|
|17|cuda / compact / clmul / union|48|37.02 / serialized|80.00|7.58|4.24|
|17|cuda / compact / clmul / union|64|49.82 / serialized|80.00|7.58|3.77|
|17|cuda / native / portable / packed|16|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed|24|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed|32|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed|48|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed|64|0.00 / none|128.00|6.64|6.64|
|18|cpu / compact / clmul / union|16|11.27 / serialized|384.00|89.74|73.43|
|18|cpu / compact / clmul / union|24|8.83 / serialized|384.00|89.74|73.46|
|18|cpu / compact / clmul / union|32|12.03 / serialized|384.00|89.74|73.50|
|18|cpu / compact / clmul / union|48|9.22 / serialized|384.00|89.74|73.37|
|18|cpu / compact / clmul / union|64|49.67 / serialized|384.00|89.74|69.94|
|18|cuda / compact / clmul / union|16|11.27 / serialized|384.00|32.01|27.86|
|18|cuda / compact / clmul / union|24|17.67 / serialized|384.00|32.01|27.20|
|18|cuda / compact / clmul / union|32|24.07 / serialized|384.00|32.01|26.53|
|18|cuda / compact / clmul / union|48|36.87 / serialized|384.00|32.01|25.41|
|18|cuda / compact / clmul / union|64|49.67 / serialized|384.00|32.01|24.61|
|18|cuda / native / portable / packed|16|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed|24|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed|32|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed|48|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed|64|0.00 / none|512.00|28.02|28.02|
