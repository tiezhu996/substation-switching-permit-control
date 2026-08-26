import { useEffect, useState } from 'react'
import { Card, Col, Row, Statistic, Table } from 'antd'
import ReactEChartsCore from 'echarts-for-react/lib/core'
import * as echarts from 'echarts/core'
import { LineChart, PieChart } from 'echarts/charts'
import { GridComponent, TitleComponent, TooltipComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import { getDashboardStats } from '@/api/dashboard'
import { formatDateTime } from '@/utils/dateFormat'
import type { ExecutionAck } from '@/types'

interface Stats {
  trend: { day: string; cnt: number }[]
  severity_distribution: { severity_level: string; cnt: number }[]
  pending_rectification: ExecutionAck[]
  plan: { total: number; completed_rate: number }
  substation_completed_rate: number
  expiring_cert_count: number
}

function normalizeStats(value: Partial<Stats> | null | undefined): Stats {
  return {
    trend: Array.isArray(value?.trend) ? value.trend : [],
    severity_distribution: Array.isArray(value?.severity_distribution) ? value.severity_distribution : [],
    pending_rectification: Array.isArray(value?.pending_rectification) ? value.pending_rectification : [],
    plan: {
      total: Number(value?.plan?.total ?? 0),
      completed_rate: Number(value?.plan?.completed_rate ?? 0),
    },
    substation_completed_rate: Number(value?.substation_completed_rate ?? 0),
    expiring_cert_count: Number(value?.expiring_cert_count ?? 0),
  }
}

echarts.use([LineChart, PieChart, GridComponent, TitleComponent, TooltipComponent, CanvasRenderer])

export default function Dashboard() {
  const [stats, setStats] = useState<Stats | null>(null)

  useEffect(() => {
    getDashboardStats().then((res: any) => setStats(normalizeStats(res?.data)))
  }, [])

  const trendOption = {
    title: { text: '近 30 天执行回执' },
    xAxis: { type: 'category', data: stats?.trend?.map((t) => t.day) || [] },
    yAxis: { type: 'value' },
    series: [{ name: '回执数', type: 'line', smooth: true, data: stats?.trend?.map((t) => t.cnt) || [] }],
  }

  const pieOption = {
    title: { text: '回执结果分布' },
    tooltip: { trigger: 'item' },
    series: [{
      type: 'pie',
      radius: '60%',
      data: stats?.severity_distribution?.map((d) => ({ name: d.severity_level === 'acknowledged' ? '已确认' : '异常', value: d.cnt })) || [],
    }],
  }

  return (
    <div>
      <Row gutter={16} style={{ marginBottom: 16 }}>
        <Col xs={24} sm={12} lg={6}><Card><Statistic title="倒闸计划总数" value={stats?.plan.total || 0} /></Card></Col>
        <Col xs={24} sm={12} lg={6}><Card><Statistic title="计划完成率" value={stats?.plan.completed_rate || 0} suffix="%" /></Card></Col>
        <Col xs={24} sm={12} lg={6}><Card><Statistic title="可操作间隔占比" value={stats?.substation_completed_rate || 0} suffix="%" /></Card></Col>
        <Col xs={24} sm={12} lg={6}><Card><Statistic title="即将过期资质" value={stats?.expiring_cert_count || 0} /></Card></Col>
      </Row>
      <Row gutter={16}>
        <Col xs={24} lg={14}><Card><ReactEChartsCore echarts={echarts} option={trendOption} style={{ height: 320 }} /></Card></Col>
        <Col xs={24} lg={10}><Card><ReactEChartsCore echarts={echarts} option={pieOption} style={{ height: 320 }} /></Card></Col>
      </Row>
      <Card title="异常执行回执" style={{ marginTop: 16 }}>
        <Table<ExecutionAck>
          rowKey="id"
          dataSource={stats?.pending_rectification || []}
          pagination={false}
          scroll={{ x: 'max-content' }}
          columns={[
            { title: '计划', dataIndex: 'plan_id', render: (value) => `#${value}` },
            { title: '步骤', dataIndex: 'step_id', render: (value) => `#${value}` },
            { title: '异常说明', dataIndex: 'abnormal_detail' },
            { title: 'Request ID', dataIndex: 'request_id' },
            { title: '时间', dataIndex: 'created_at', render: formatDateTime },
          ]}
        />
      </Card>
    </div>
  )
}
