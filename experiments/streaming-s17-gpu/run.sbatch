#!/bin/bash
#SBATCH --job-name=depir-s17-stream
#SBATCH --partition=gpuq
#SBATCH --nodes=1
#SBATCH --ntasks=1
#SBATCH --cpus-per-task=4
#SBATCH --mem=16G
#SBATCH --gres=gpu:h200:1
#SBATCH --time=48:00:00
#SBATCH --no-requeue
set -euo pipefail
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
cd /hpc/home/crypto/tmour/sk-DEPIR
if [[ "${1:-}" == --gpu-blocks ]]; then
    shift
    exec python3 -B experiments/streaming-s17-gpu/run-gpu-blocks.py "$@"
fi
if [[ "${1:-}" == --packed-fields ]]; then
    shift
    exec python3 -B experiments/streaming-s17-gpu/run-byte.py "$@"
fi
exec python3 -B experiments/streaming-s17-gpu/run.py "$@"
