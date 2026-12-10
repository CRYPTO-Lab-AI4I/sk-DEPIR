#!/bin/bash
#SBATCH --job-name=depir-s15-cpu
#SBATCH --partition=gpuq
#SBATCH --nodes=1
#SBATCH --ntasks=1
#SBATCH --cpus-per-task=4
#SBATCH --mem=16G
#SBATCH --time=05:00:00
#SBATCH --no-requeue
set -euo pipefail
module load slurm/slurm/25.05 gcc/14.2.0
cd /hpc/home/crypto/tmour/sk-DEPIR
exec python3 -B experiments/streaming-s15-cpu/run.py "$@"
