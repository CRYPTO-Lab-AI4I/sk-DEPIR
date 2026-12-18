# Complete forecast grid

All times below are hypotheses in hours. Coupled curve source: verified. Four CPU workers;one H200 for CUDA.20% headroom(min2 GiB),256 MiB transport reserve,4-MiB verified chunks,assumed100 MiB/s input/output +5 ms/fetch +50-ms commit.

Native row/column phase share assumed 0.93. CPU clmul uses verified field-matched callbacks;cache interaction and complete phase compute share remain unmeasured. Portable-only/no-gain sensitivities retained. No GPU arithmetic gain assumed.

Cache composition residual-native;layout cohort scalar;layout transfer 0.5. Native callback work is not cacheable in residual mode. Layout gains touch only measured row/column layout at64MiB,not callback/I/O/output.

Explicit codec cohort native;codec Taylor gain transfer 0.5. Native codec ratios apply only to residual union Taylor,not original packed time. Go cohort and zero/full sensitivities remain independent;no codec gain outside measured compact union/clmul.

Taylor-only gain transfer fraction assumed 0.5. Native-file/s16/portable-CPU union costs excluded;packed alternatives and zero/full transfer sensitivities retained.

|s|Backend / family / CPU arithmetic / snapshot / codec / layout|RAM GiB|Nominal cache GiB / format|Peak work GiB|No cache-response hours|Nominal hours|
|---|---|---|---|---|---|---|
|16|cpu / compact / portable / packed / go / scalar|16|11.45 / native|20.00|3.93|3.56|
|16|cpu / compact / portable / packed / go / scalar|24|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable / packed / go / scalar|32|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable / packed / go / scalar|48|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable / packed / go / scalar|64|16.00 / native|20.00|3.93|3.48|
|16|cuda / compact / portable / packed / go / scalar|16|11.45 / native|20.00|1.01|0.77|
|16|cuda / compact / portable / packed / go / scalar|24|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable / packed / go / scalar|32|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable / packed / go / scalar|48|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable / packed / go / scalar|64|16.00 / native|20.00|1.01|0.71|
|16|cuda / native / portable / packed / go / scalar|16|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed / go / scalar|24|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed / go / scalar|32|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed / go / scalar|48|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed / go / scalar|64|0.00 / none|20.00|0.96|0.96|
|17|cpu / compact / clmul / union / native / scalar|16|11.42 / native|80.00|21.21|14.42|
|17|cpu / compact / clmul / union / native / scalar|24|17.82 / serialized|80.00|21.21|13.92|
|17|cpu / compact / clmul / union / native / scalar|32|24.22 / serialized|80.00|21.21|13.82|
|17|cpu / compact / clmul / union / native / scalar|48|37.02 / serialized|80.00|21.21|13.84|
|17|cpu / compact / clmul / union / native / scalar|64|49.82 / serialized|80.00|21.21|13.36|
|17|cuda / compact / clmul / union / native / scalar|16|11.42 / serialized|80.00|7.58|5.61|
|17|cuda / compact / clmul / union / native / scalar|24|17.82 / serialized|80.00|7.58|5.02|
|17|cuda / compact / clmul / union / native / scalar|32|24.22 / serialized|80.00|7.58|4.84|
|17|cuda / compact / clmul / union / native / scalar|48|37.02 / serialized|80.00|7.58|4.10|
|17|cuda / compact / clmul / union / native / scalar|64|49.82 / serialized|80.00|7.58|3.66|
|17|cuda / native / portable / packed / go / scalar|16|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed / go / scalar|24|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed / go / scalar|32|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed / go / scalar|48|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed / go / scalar|64|0.00 / none|128.00|6.64|6.64|
|18|cpu / compact / clmul / union / native / scalar|16|11.27 / serialized|384.00|89.74|63.17|
|18|cpu / compact / clmul / union / native / scalar|24|8.83 / serialized|384.00|89.74|63.18|
|18|cpu / compact / clmul / union / native / scalar|32|12.03 / serialized|384.00|89.74|63.20|
|18|cpu / compact / clmul / union / native / scalar|48|9.22 / serialized|384.00|89.74|63.15|
|18|cpu / compact / clmul / union / native / scalar|64|49.67 / serialized|384.00|89.74|61.70|
|18|cuda / compact / clmul / union / native / scalar|16|11.27 / serialized|384.00|32.01|26.62|
|18|cuda / compact / clmul / union / native / scalar|24|17.67 / serialized|384.00|32.01|25.99|
|18|cuda / compact / clmul / union / native / scalar|32|24.07 / serialized|384.00|32.01|25.37|
|18|cuda / compact / clmul / union / native / scalar|48|36.87 / serialized|384.00|32.01|24.31|
|18|cuda / compact / clmul / union / native / scalar|64|49.67 / serialized|384.00|32.01|23.56|
|18|cuda / native / portable / packed / go / scalar|16|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed / go / scalar|24|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed / go / scalar|32|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed / go / scalar|48|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed / go / scalar|64|0.00 / none|512.00|28.02|28.02|
