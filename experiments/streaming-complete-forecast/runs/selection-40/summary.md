# Complete forecast grid

All times below are hypotheses in hours. Coupled curve source: verified. Four CPU workers;one H200 for CUDA.20% headroom(min2 GiB),256 MiB transport reserve,4-MiB verified chunks,assumed100 MiB/s input/output +5 ms/fetch +50-ms commit.

|s|Backend / family|RAM GiB|Nominal cache GiB / format|Peak work GiB|No cache-response hours|Nominal hours|
|---|---|---|---|---|---|---|
|16|cpu / compact|40|16.00 / native|20.00|3.93|3.48|
|16|cuda / compact|40|16.00 / native|20.00|1.01|0.71|
|16|cuda / native|40|0.00 / none|20.00|0.96|0.96|
|17|cpu / compact|40|30.62 / serialized|80.00|21.21|17.98|
|17|cuda / compact|40|30.62 / serialized|80.00|7.58|5.37|
|17|cuda / native|40|0.00 / none|128.00|6.64|6.64|
|18|cpu / compact|40|7.62 / serialized|384.00|89.74|88.05|
|18|cuda / compact|40|30.47 / serialized|384.00|32.01|28.82|
|18|cuda / native|40|0.00 / none|512.00|28.02|28.02|
