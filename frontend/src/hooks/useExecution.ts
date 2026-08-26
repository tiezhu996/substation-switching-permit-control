import { useState } from 'react'
import { message } from 'antd'
import { assignExecution, rectifyExecution, closeExecution, getExecution } from '@/api/execution'
import type { ExecutionAck } from '@/types'

export function useExecution() {
  const [loading, setLoading] = useState(false)
  const [execution, setExecution] = useState<ExecutionAck | null>(null)

  async function load(id: number) {
    setLoading(true)
    try {
      const res: any = await getExecution(id)
      setExecution(res.data)
    } finally {
      setLoading(false)
    }
  }

  async function assign(id: number) {
    await assignExecution(id)
    message.success('已指派调查')
    await load(id)
  }

  async function rectify(id: number, measures: string, deadline?: string) {
    await rectifyExecution(id, { measures, deadline })
    message.success('整改已提交')
    await load(id)
  }

  async function close(id: number) {
    await closeExecution(id)
    message.success('事件已关闭')
    await load(id)
  }

  return { loading, execution, load, assign, rectify, close }
}
