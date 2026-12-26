import Editor, { loader } from '@monaco-editor/react'
import * as monaco from 'monaco-editor'
import EditorWorker from 'monaco-editor/editor/editor.worker.js?worker'

// 内网/离线环境不能用 CDN 的 monaco，本地打包并注册 worker
;(self as unknown as { MonacoEnvironment?: unknown }).MonacoEnvironment = {
  getWorker: () => new EditorWorker(),
}

// 依赖树里存在多份 monaco 类型声明，这里收敛为运行时对象
loader.config({ monaco: monaco as never })

export default Editor
