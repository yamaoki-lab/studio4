// Go サーバが実行時に圧縮しなくて済むよう, dist 内の各ファイルの隣に .br ファイルと .gz ファイルを書き出す.
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { brotliCompressSync, gzipSync } from 'node:zlib'

const dist = join(import.meta.dirname, 'dist')

for (const entry of readdirSync(dist, { recursive: true, withFileTypes: true })) {
  if (!entry.isFile()) continue
  const path = join(entry.parentPath, entry.name)
  const data = readFileSync(path)
  // Brotli の既定の品質はすでに最高である.
  for (const [suffix, compressed] of [
    ['.br', brotliCompressSync(data)],
    ['.gz', gzipSync(data, { level: 9 })],
  ] as const) {
    // 画像とフォントはすでに圧縮されていることが多い.
    if (compressed.length < data.length) writeFileSync(path + suffix, compressed)
  }
}
