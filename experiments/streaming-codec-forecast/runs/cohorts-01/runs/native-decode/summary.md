# Complete forecast grid

All times below are hypotheses in hours. Coupled curve source: verified. Four CPU workers;one H200 for CUDA.20% headroom(min2 GiB),256 MiB transport reserve,4-MiB verified chunks,assumed100 MiB/s input/output +5 ms/fetch +50-ms commit.

Native row/column phase share assumed 0.5. CPU clmul uses verified field-matched callbacks;cache interaction and complete phase compute share remain unmeasured. Portable-only/no-gain sensitivities retained. No GPU arithmetic gain assumed.

Explicit codec cohort native-decode;codec Taylor gain transfer 0.5. Native codec ratios apply only to residual union Taylor,not original packed time. Go cohort and zero/full sensitivities remain independent;no codec gain outside measured compact union/clmul.

Taylor-only gain transfer fraction assumed 0.5. Native-file/s16/portable-CPU union costs excluded;packed alternatives and zero/full transfer sensitivities retained.

|s|Backend / family / CPU arithmetic / snapshot / codec|RAM GiB|Nominal cache GiB / format|Peak work GiB|No cache-response hours|Nominal hours|
|---|---|---|---|---|---|---|
|16|cpu / compact / portable / packed / go|16|11.45 / native|20.00|3.93|3.56|
|16|cpu / compact / portable / packed / go|24|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable / packed / go|32|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable / packed / go|48|16.00 / native|20.00|3.93|3.48|
|16|cpu / compact / portable / packed / go|64|16.00 / native|20.00|3.93|3.48|
|16|cuda / compact / portable / packed / go|16|11.45 / native|20.00|1.01|0.77|
|16|cuda / compact / portable / packed / go|24|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable / packed / go|32|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable / packed / go|48|16.00 / native|20.00|1.01|0.71|
|16|cuda / compact / portable / packed / go|64|16.00 / native|20.00|1.01|0.71|
|16|cuda / native / portable / packed / go|16|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed / go|24|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed / go|32|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed / go|48|0.00 / none|20.00|0.96|0.96|
|16|cuda / native / portable / packed / go|64|0.00 / none|20.00|0.96|0.96|
|17|cpu / compact / clmul / union / native-decode|16|11.42 / native|80.00|21.21|15.87|
|17|cpu / compact / clmul / union / native-decode|24|17.82 / serialized|80.00|21.21|14.69|
|17|cpu / compact / clmul / union / native-decode|32|24.22 / serialized|80.00|21.21|14.45|
|17|cpu / compact / clmul / union / native-decode|48|37.02 / serialized|80.00|21.21|14.50|
|17|cpu / compact / clmul / union / native-decode|64|49.82 / serialized|80.00|21.21|13.37|
|17|cuda / compact / clmul / union / native-decode|16|11.42 / serialized|80.00|7.58|5.60|
|17|cuda / compact / clmul / union / native-decode|24|17.82 / serialized|80.00|7.58|5.01|
|17|cuda / compact / clmul / union / native-decode|32|24.22 / serialized|80.00|7.58|4.83|
|17|cuda / compact / clmul / union / native-decode|48|37.02 / serialized|80.00|7.58|4.09|
|17|cuda / compact / clmul / union / native-decode|64|49.82 / serialized|80.00|7.58|3.65|
|17|cuda / native / portable / packed / go|16|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed / go|24|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed / go|32|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed / go|48|0.00 / none|128.00|6.64|6.64|
|17|cuda / native / portable / packed / go|64|0.00 / none|128.00|6.64|6.64|
|18|cpu / compact / clmul / union / native-decode|16|11.27 / serialized|384.00|89.74|72.66|
|18|cpu / compact / clmul / union / native-decode|24|8.83 / serialized|384.00|89.74|72.69|
|18|cpu / compact / clmul / union / native-decode|32|12.03 / serialized|384.00|89.74|72.73|
|18|cpu / compact / clmul / union / native-decode|48|9.22 / serialized|384.00|89.74|72.60|
|18|cpu / compact / clmul / union / native-decode|64|49.67 / serialized|384.00|89.74|69.21|
|18|cuda / compact / clmul / union / native-decode|16|11.27 / serialized|384.00|32.01|26.70|
|18|cuda / compact / clmul / union / native-decode|24|17.67 / serialized|384.00|32.01|26.07|
|18|cuda / compact / clmul / union / native-decode|32|24.07 / serialized|384.00|32.01|25.44|
|18|cuda / compact / clmul / union / native-decode|48|36.87 / serialized|384.00|32.01|24.38|
|18|cuda / compact / clmul / union / native-decode|64|49.67 / serialized|384.00|32.01|23.63|
|18|cuda / native / portable / packed / go|16|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed / go|24|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed / go|32|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed / go|48|0.00 / none|512.00|28.02|28.02|
|18|cuda / native / portable / packed / go|64|0.00 / none|512.00|28.02|28.02|
