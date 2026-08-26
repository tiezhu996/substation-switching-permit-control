import { useEffect, useState } from 'react'
import { Button, Card, Descriptions, Modal, Select, Space, Table, message } from 'antd'
import { getPlan, listPlans, reviewPlan, submitPlan } from '@/api/plan'
import ConfirmDialog from '@/components/common/ConfirmDialog'
import PlanStatusBadge from '@/components/common/PlanStatusBadge'
import RoleGuard from '@/components/common/RoleGuard'
import StepTimeline from '@/components/common/StepTimeline'
import { useAuthStore } from '@/stores/authStore'
import type { PermitStep, SwitchingPlan } from '@/types'

type PendingAction = { id: number; kind: 'submit' | 'approve' | 'reject'; name: string } | null

export default function PermitReview() {
  const user = useAuthStore((state) => state.user)
  const [list, setList] = useState<SwitchingPlan[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [status, setStatus] = useState('review')
  const [detail, setDetail] = useState<{ plan: SwitchingPlan; items: PermitStep[] } | null>(null)
  const [pending, setPending] = useState<PendingAction>(null)

  async function load() {
    const res: any = await listPlans({ page, page_size: pageSize, status: status || undefined })
    setList(res.data.list)
    setTotal(res.data.total)
  }

  useEffect(() => {
    load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [page, pageSize, status])

  async function openDetail(id: number) {
    const res: any = await getPlan(id)
    setDetail(res.data)
  }

  async function applyAction() {
    if (!pending) return
    if (pending.kind === 'submit') {
      await submitPlan(pending.id)
      message.success('计划已提交双人复核')
    } else if (pending.kind === 'approve') {
      await reviewPlan(pending.id, 'approved', '许可步骤、操作资质与风险措施已核对')
      message.success('计划已批准')
    } else {
      await reviewPlan(pending.id, 'aborted', '风险措施不完整，本次许可终止')
      message.success('计划已驳回并终止')
    }
    setPending(null)
    await load()
  }

  return (
    <Card title="许可双人复核">
      <Space wrap style={{ marginBottom: 16 }}>
        <Select
          value={status || undefined}
          allowClear
          placeholder="全部状态"
          style={{ width: 150 }}
          options={[
            { label: '草稿', value: 'draft' },
            { label: '待复核', value: 'review' },
            { label: '已批准', value: 'approved' },
            { label: '已终止', value: 'aborted' },
          ]}
          onChange={(value) => { setStatus(value || ''); setPage(1) }}
        />
      </Space>
      <Table<SwitchingPlan>
        rowKey="id"
        dataSource={list}
        scroll={{ x: 'max-content' }}
        pagination={{ current: page, pageSize, total, onChange: (p, ps) => { setPage(p); setPageSize(ps) } }}
        columns={[
          { title: '计划', dataIndex: 'name' },
          { title: '版本', dataIndex: 'version', render: (value) => `v${value}` },
          { title: '风险', dataIndex: 'risk_level' },
          { title: '创建人', dataIndex: 'created_by', render: (value) => `#${value}` },
          { title: '复核人', dataIndex: 'reviewed_by', render: (value) => value ? `#${value}` : '-' },
          { title: '状态', dataIndex: 'status', render: (value) => <PlanStatusBadge status={value} /> },
          {
            title: '操作', fixed: 'right', render: (_, row) => <Space>
              <Button size="small" onClick={() => openDetail(row.id)}>查看</Button>
              {row.status === 'draft' && row.created_by === user?.id && <Button size="small" type="primary" onClick={() => setPending({ id: row.id, kind: 'submit', name: row.name })}>提交复核</Button>}
              <RoleGuard roles={['admin', 'safety_manager']}>
                {row.status === 'review' && row.created_by !== user?.id && <>
                  <Button size="small" type="primary" onClick={() => setPending({ id: row.id, kind: 'approve', name: row.name })}>批准</Button>
                  <Button size="small" danger onClick={() => setPending({ id: row.id, kind: 'reject', name: row.name })}>驳回</Button>
                </>}
              </RoleGuard>
            </Space>,
          },
        ]}
      />

      <Modal title={detail?.plan.name || '许可详情'} open={!!detail} onCancel={() => setDetail(null)} footer={null} width={680}>
        {detail && <>
          <Descriptions size="small" column={2} style={{ marginBottom: 16 }}>
            <Descriptions.Item label="状态"><PlanStatusBadge status={detail.plan.status} /></Descriptions.Item>
            <Descriptions.Item label="风险等级">{detail.plan.risk_level}</Descriptions.Item>
            <Descriptions.Item label="创建 / 提交">#{detail.plan.created_by} / {detail.plan.submitted_by ? `#${detail.plan.submitted_by}` : '-'}</Descriptions.Item>
            <Descriptions.Item label="复核人">{detail.plan.reviewed_by ? `#${detail.plan.reviewed_by}` : '-'}</Descriptions.Item>
            <Descriptions.Item label="复核意见" span={2}>{detail.plan.review_comment || '-'}</Descriptions.Item>
            <Descriptions.Item label="Request ID" span={2}>{detail.plan.request_id || '-'}</Descriptions.Item>
          </Descriptions>
          <StepTimeline steps={detail.items} />
        </>}
      </Modal>

      <ConfirmDialog
        open={!!pending}
        title={pending?.kind === 'submit' ? '提交双人复核' : pending?.kind === 'approve' ? '批准倒闸许可' : '驳回并终止许可'}
        detail={pending ? `${pending.name}：该操作将写入不可逆审计记录。` : ''}
        danger={pending?.kind === 'reject'}
        onConfirm={applyAction}
        onCancel={() => setPending(null)}
      />
    </Card>
  )
}
