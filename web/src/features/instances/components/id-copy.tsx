import { CopyValue } from './copy-value'

/** 等宽 ID + 复制按钮，用于云实例 ID / 平台实例 ID */
export function IdCopy({
  value,
  className,
}: {
  value?: string
  className?: string
}) {
  return (
    <CopyValue value={value} className={className}>
      <span className='max-w-44 truncate font-mono text-xs'>{value}</span>
    </CopyValue>
  )
}
