import { useEffect, useState } from 'react'
import { Button, Card, Form, Input, Modal, Select, Space, Table, Tag, message } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { createSubstation } from '@/api/substation'
import RoleGuard from '@/components/common/RoleGuard'
import { useSubstationStore } from '@/stores/substationStore'
import type { Substation } from '@/types'

const stateOptions = [
  { label: '可操作', value: 'available', color: 'green' },
  { label: '检修中', value: 'maintenance', color: 'orange' },
  { label: '已隔离', value: 'isolated', color: 'red' },
]

export default function SubstationManage() {
  const store = useSubstationStore()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [state, setState] = useState('')
  const [open, setOpen] = useState(false)
  const [form] = Form.useForm()

  async function load() {
    await store.fetchList({ page, page_size: pageSize, operational_state: state || undefined })
  }

  useEffect(() => {
    load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [page, pageSize, state])

  async function onCreate() {
    const values = await form.validateFields()
    await createSubstation(values)
    message.success('变电站间隔创建成功')
    setOpen(false)
    form.resetFields()
    setPage(1)
    await load()
  }

  return (
    <Card title="站点与间隔拓扑">
      <Space wrap style={{ marginBottom: 16 }}>
        <Select
          placeholder="运行状态"
          allowClear
          style={{ width: 140 }}
          options={stateOptions}
          onChange={(value) => { setState(value || ''); setPage(1) }}
        />
        <RoleGuard roles={['admin', 'safety_manager']}>
          <Button type="primary" icon={<PlusOutlined />} onClick={() => setOpen(true)}>新增间隔</Button>
        </RoleGuard>
      </Space>
      <Table<Substation>
        rowKey="id"
        dataSource={store.list}
        scroll={{ x: 'max-content' }}
        pagination={{ current: page, pageSize, total: store.total, onChange: (p, ps) => { setPage(p); setPageSize(ps) } }}
        columns={[
          { title: '站点编码', dataIndex: 'code' },
          { title: '变电站', dataIndex: 'name' },
          { title: '电压等级', dataIndex: 'voltage_level' },
          { title: '间隔', dataIndex: 'bay' },
          {
            title: '运行状态', dataIndex: 'operational_state', render: (value) => {
              const option = stateOptions.find((item) => item.value === value)
              return <Tag color={option?.color}>{option?.label || value}</Tag>
            },
          },
        ]}
      />
      <Modal title="新增变电站间隔" open={open} onOk={onCreate} onCancel={() => setOpen(false)} width={520}>
        <Form form={form} layout="vertical" initialValues={{ operational_state: 'available' }}>
          <Form.Item name="code" label="站点编码" rules={[{ required: true }]}><Input placeholder="例如 SUB-C-110" /></Form.Item>
          <Form.Item name="name" label="变电站名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="voltage_level" label="电压等级" rules={[{ required: true }]}><Select options={['10kV', '35kV', '110kV', '220kV', '500kV'].map((value) => ({ label: value, value }))} /></Form.Item>
          <Form.Item name="bay" label="间隔" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="operational_state" label="运行状态" rules={[{ required: true }]}><Select options={stateOptions} /></Form.Item>
        </Form>
      </Modal>
    </Card>
  )
}
