#!/bin/bash
#SBATCH --job-name=depir-s18-stream-prepare
#SBATCH --partition=gpuq
#SBATCH --nodes=1
#SBATCH --ntasks=1
#SBATCH --cpus-per-task=4
#SBATCH --mem=16G
#SBATCH --time=8:00:00
#SBATCH --no-requeue
set -euo pipefail
module load slurm/slurm/25.05 gcc/14.2.0
cd /hpc/home/crypto/tmour/sk-DEPIR
exec python3 -B experiments/streaming-s18-full/run.py --role prepare "$@"
