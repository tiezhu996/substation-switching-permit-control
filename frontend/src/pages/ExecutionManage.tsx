import { useEffect, useState } from 'react'
import { Alert, Button, Card, Descriptions, Input, Modal, Select, Space, Table, message } from 'antd'
import { getPlan, listPlans, startPlan } from '@/api/plan'
import { listExecutions, reportExecution } from '@/api/execution'
import ConfirmDialog from '@/components/common/ConfirmDialog'
import PlanStatusBadge from '@/components/common/PlanStatusBadge'
import StepTimeline from '@/components/common/StepTimeline'
import { formatDateTime } from '@/utils/dateFormat'
import type { ExecutionAck, PermitStep, StepTransition, SwitchingPlan } from '@/types'

interface PlanDetail {
  plan: SwitchingPlan
  items: PermitStep[]
  transitions: StepTransition[]
}

export default function ExecutionManage() {
  const [plans, setPlans] = useState<SwitchingPlan[]>([])
  const [selectedID, setSelectedID] = useState<number>()
  const [detail, setDetail] = useState<PlanDetail | null>(null)
  const [acks, setAcks] = useState<ExecutionAck[]>([])
  const [pending, setPending] = useState<{ kind: 'start' | 'ack'; step?: PermitStep } | null>(null)
  const [failureStep, setFailureStep] = useState<PermitStep | null>(null)
  const [failureDetail, setFailureDetail] = useState('')

  async function loadPlans() {
    const [approved, executing]: any[] = await Promise.all([
      listPlans({ page: 1, page_size: 200, status: 'approved' }),
      listPlans({ page: 1, page_size: 200, status: 'executing' }),
    ])
    setPlans([...approved.data.list, ...executing.data.list])
  }

  async function loadDetail(id: number) {
    const [planRes, ackRes]: any[] = await Promise.all([
      getPlan(id),
      listExecutions({ page: 1, page_size: 200, plan_id: id }),
    ])
    setDetail(planRes.data)
    setAcks(ackRes.data.list)
  }

  useEffect(() => { loadPlans() }, [])

  async function confirmAction() {
    if (!pending || !selectedID) return
    if (pending.kind === 'start') {
      await startPlan(selectedID)
      message.success('计划已进入执行态')
    } else if (pending.step) {
      await reportExecution({ plan_id: selectedID, step_id: pending.step.id, result: 'acknowledged', abnormal_detail: '' })
      message.success('步骤回执已确认，下一前置步骤已解锁')
    }
    setPending(null)
    await Promise.all([loadDetail(selectedID), loadPlans()])
  }

  async function submitFailure() {
    if (!selectedID || !failureStep || !failureDetail.trim()) {
      message.error('请填写异常说明')
      return
    }
    await reportExecution({ plan_id: selectedID, step_id: failureStep.id, result: 'failed', abnormal_detail: failureDetail.trim() })
    message.success('异常回执已记录，计划已终止')
    setFailureStep(null)
    setFailureDetail('')
    await Promise.all([loadDetail(selectedID), loadPlans()])
  }

  const readyStep = detail?.items.find((step) => step.status === 'ready')

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <Card title="倒闸执行回执">
        <Space wrap>
          <Select
            placeholder="选择已批准或执行中的计划"
            style={{ width: 'min(100%, 420px)' }}
            value={selectedID}
            options={plans.map((plan) => ({ label: `${plan.name} · ${plan.status}`, value: plan.id }))}
            onChange={(id) => { setSelectedID(id); loadDetail(id) }}
          />
          {detail?.plan.status === 'approved' && <Button type="primary" onClick={() => setPending({ kind: 'start' })}>开始执行</Button>}
        </Space>
      </Card>

      {detail && <Card title={detail.plan.name} extra={<PlanStatusBadge status={detail.plan.status} />}>
        <Descriptions size="small" column={{ xs: 1, sm: 2 }} style={{ marginBottom: 16 }}>
          <Descriptions.Item label="版本">v{detail.plan.version}</Descriptions.Item>
          <Descriptions.Item label="风险等级">{detail.plan.risk_level}</Descriptions.Item>
          <Descriptions.Item label="批准人">#{detail.plan.reviewed_by}</Descriptions.Item>
          <Descriptions.Item label="最近 Request ID">{detail.plan.request_id || '-'}</Descriptions.Item>
        </Descriptions>
        {detail.plan.status === 'approved' && <Alert type="info" showIcon message="计划已获双人批准，启动后才可确认第一步。" style={{ marginBottom: 16 }} />}
        {detail.plan.status === 'executing' && readyStep && <Alert type="warning" showIcon message={`当前可执行：${readyStep.sequence}. ${readyStep.item_name}`} style={{ marginBottom: 16 }} />}
        <StepTimeline steps={detail.items} />
        {detail.plan.status === 'executing' && readyStep && <Space wrap>
          <Button type="primary" onClick={() => setPending({ kind: 'ack', step: readyStep })}>确认完成当前步骤</Button>
          <Button danger onClick={() => setFailureStep(readyStep)}>记录异常并终止</Button>
        </Space>}
      </Card>}

      {detail && <Card title="不可逆回执记录">
        <Table<ExecutionAck>
          rowKey="id"
          dataSource={acks}
          pagination={false}
          scroll={{ x: 'max-content' }}
          columns={[
            { title: '步骤', dataIndex: 'step_id', render: (value) => `#${value}` },
            { title: '结果', dataIndex: 'result', render: (value) => value === 'acknowledged' ? '已确认' : '异常' },
            { title: '操作人', dataIndex: 'operator_id', render: (value) => `#${value}` },
            { title: '异常说明', dataIndex: 'abnormal_detail', render: (value) => value || '-' },
            { title: 'Request ID', dataIndex: 'request_id' },
            { title: '时间', dataIndex: 'created_at', render: formatDateTime },
          ]}
        />
      </Card>}

      <ConfirmDialog
        open={!!pending}
        title={pending?.kind === 'start' ? '启动倒闸执行' : '确认当前步骤'}
        detail={pending?.kind === 'start' ? '启动后计划进入执行态，只能按前置顺序逐步确认。' : `确认“${pending?.step?.item_name || ''}”已完成？该回执不可撤销。`}
        onConfirm={confirmAction}
        onCancel={() => setPending(null)}
      />

      <Modal title="记录步骤异常" open={!!failureStep} onOk={submitFailure} onCancel={() => setFailureStep(null)} okButtonProps={{ danger: true }} okText="终止计划">
        <Input.TextArea rows={4} value={failureDetail} onChange={(event) => setFailureDetail(event.target.value)} placeholder="填写现场异常、联锁或位置不一致情况" />
      </Modal>
    </Space>
  )
}
