#!/bin/bash
#SBATCH --job-name=depir-s16-pair-audit
#SBATCH --partition=gpuq
#SBATCH --nodes=1
#SBATCH --ntasks=1
#SBATCH --cpus-per-task=4
#SBATCH --mem=16G
#SBATCH --time=00:10:00
#SBATCH --no-requeue
set -euo pipefail
module load slurm/slurm/25.05
cd /hpc/home/crypto/tmour/sk-DEPIR
exec timeout --signal=TERM --kill-after=15s 480s python3 -B experiments/streaming-s16-batches/verify.py "$@"
