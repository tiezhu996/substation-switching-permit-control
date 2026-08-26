import { useEffect, useState } from 'react'
import { Button, Card, DatePicker, Descriptions, Form, Input, Modal, Select, Space, Table, Tag, message } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { createPlan, getPlan } from '@/api/plan'
import { listSubstations } from '@/api/substation'
import PlanStatusBadge from '@/components/common/PlanStatusBadge'
import StepTimeline from '@/components/common/StepTimeline'
import { useAuthStore } from '@/stores/authStore'
import { usePlanStore } from '@/stores/planStore'
import { formatDateTime } from '@/utils/dateFormat'
import type { PermitStep, StepTransition, Substation, SwitchingPlan } from '@/types'

const typeOptions = [
  { label: '例行计划', value: 'routine' },
  { label: '专项计划', value: 'special' },
  { label: '班前计划', value: 'pre_shift' },
  { label: '应急计划', value: 'emergency' },
]
const riskOptions = [
  { label: '低风险', value: 'low', color: 'green' },
  { label: '中风险', value: 'medium', color: 'blue' },
  { label: '高风险', value: 'high', color: 'orange' },
  { label: '重大风险', value: 'critical', color: 'red' },
]

interface Detail {
  plan: SwitchingPlan
  items: PermitStep[]
  transitions: StepTransition[]
}

export default function PlanManage() {
  const store = usePlanStore()
  const user = useAuthStore((state) => state.user)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [statusFilter, setStatusFilter] = useState('')
  const [stations, setStations] = useState<Substation[]>([])
  const [open, setOpen] = useState(false)
  const [detail, setDetail] = useState<Detail | null>(null)
  const [form] = Form.useForm()

  async function load() {
    await store.fetchList({ page, page_size: pageSize, status: statusFilter || undefined })
  }

  useEffect(() => {
    load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [page, pageSize, statusFilter])

  useEffect(() => {
    listSubstations({ page: 1, page_size: 200 }).then((res: any) => setStations(res.data.list))
  }, [])

  async function onCreate() {
    const values = await form.validateFields()
    await createPlan({
      substation_id: values.substation_id,
      name: values.name,
      plan_type: values.plan_type,
      risk_level: values.risk_level,
      area: values.area,
      plan_date: values.plan_date.toISOString(),
      inspector_id: user?.id,
      items: values.items.map((itemName: string) => ({ item_name: itemName })),
    })
    message.success('倒闸计划草稿创建成功')
    setOpen(false)
    form.resetFields()
    setPage(1)
    await load()
  }

  async function openDetail(id: number) {
    const res: any = await getPlan(id)
    setDetail(res.data)
  }

  return (
    <Card title="倒闸计划编排">
      <Space wrap style={{ marginBottom: 16 }}>
        <Select
          placeholder="计划状态"
          allowClear
          style={{ width: 140 }}
          options={['draft', 'review', 'approved', 'executing', 'completed', 'aborted'].map((value) => ({ label: value, value }))}
          onChange={(value) => { setStatusFilter(value || ''); setPage(1) }}
        />
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setOpen(true)}>创建倒闸计划</Button>
      </Space>
      <Table<SwitchingPlan>
        rowKey="id"
        dataSource={store.list}
        scroll={{ x: 'max-content' }}
        pagination={{ current: page, pageSize, total: store.total, onChange: (p, ps) => { setPage(p); setPageSize(ps) } }}
        columns={[
          { title: '版本', dataIndex: 'version', render: (value) => `v${value}` },
          { title: '计划名称', dataIndex: 'name' },
          { title: '区域', dataIndex: 'area' },
          { title: '风险', dataIndex: 'risk_level', render: (value) => { const item = riskOptions.find((option) => option.value === value); return <Tag color={item?.color}>{item?.label || value}</Tag> } },
          { title: '计划时间', dataIndex: 'plan_date', render: formatDateTime },
          { title: '状态', dataIndex: 'status', render: (value) => <PlanStatusBadge status={value} /> },
          { title: '创建人', dataIndex: 'created_by', render: (value) => `#${value}` },
          { title: '操作', fixed: 'right', render: (_, row) => <Button size="small" onClick={() => openDetail(row.id)}>查看步骤</Button> },
        ]}
      />

      <Modal title="创建倒闸计划" open={open} onOk={onCreate} onCancel={() => setOpen(false)} width={600}>
        <Form form={form} layout="vertical" initialValues={{ plan_type: 'routine', risk_level: 'medium' }}>
          <Form.Item name="substation_id" label="变电站 / 间隔" rules={[{ required: true }]}>
            <Select options={stations.map((station) => ({ label: `${station.code} · ${station.name} / ${station.bay}`, value: station.id }))} />
          </Form.Item>
          <Form.Item name="name" label="计划名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Space wrap style={{ width: '100%' }}>
            <Form.Item name="plan_type" label="计划类型" rules={[{ required: true }]}><Select style={{ width: 180 }} options={typeOptions} /></Form.Item>
            <Form.Item name="risk_level" label="风险等级" rules={[{ required: true }]}><Select style={{ width: 180 }} options={riskOptions} /></Form.Item>
          </Space>
          <Form.Item name="area" label="操作区域"><Input /></Form.Item>
          <Form.Item name="plan_date" label="计划时间" rules={[{ required: true }]}><DatePicker showTime style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="items" label="许可步骤（输入后回车）" rules={[{ required: true }]}>
            <Select mode="tags" open={false} placeholder="按执行顺序录入步骤" />
          </Form.Item>
        </Form>
      </Modal>

      <Modal title={detail?.plan.name || '计划详情'} open={!!detail} onCancel={() => setDetail(null)} footer={null} width={680}>
        {detail && <>
          <Descriptions size="small" column={2} style={{ marginBottom: 16 }}>
            <Descriptions.Item label="状态"><PlanStatusBadge status={detail.plan.status} /></Descriptions.Item>
            <Descriptions.Item label="版本">v{detail.plan.version}</Descriptions.Item>
            <Descriptions.Item label="创建人">#{detail.plan.created_by}</Descriptions.Item>
            <Descriptions.Item label="复核人">{detail.plan.reviewed_by ? `#${detail.plan.reviewed_by}` : '-'}</Descriptions.Item>
            <Descriptions.Item label="Request ID" span={2}>{detail.plan.request_id || '-'}</Descriptions.Item>
          </Descriptions>
          <StepTimeline steps={detail.items} />
        </>}
      </Modal>
    </Card>
  )
}
