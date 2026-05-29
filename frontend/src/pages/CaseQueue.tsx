import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Table, Card, Group, Text, Badge, Pagination, Button, Modal, TextInput, Select, Stack, Loader } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useCases } from '../hooks/useCases'
import { caseApi } from '../api/cases'
import { formatDate } from '../utils/format'
import StageBadge from '../components/StageBadge'

function CaseQueue() {
  const navigate = useNavigate()
  const [page, setPage] = useState(1)
  const { data, loading, error } = useCases(page, 10)
  const [opened, { open, close }] = useDisclosure(false)
  const [formData, setFormData] = useState({
    caseNo: '',
    leadAlias: '',
    region: '',
    productLine: '',
    openedBy: '',
  })

  const handleCreate = async () => {
    try {
      await caseApi.create({
        ...formData,
        currentStage: '待评分',
      })
      close()
      window.location.reload()
    } catch (err) {
      console.error('Failed to create case:', err)
    }
  }

  if (loading) return <Loader />
  if (error) return <Text c="red">加载失败: {error.message}</Text>

  return (
    <div>
      <Group justify="space-between" mb="md">
        <Text size="xl" fw={700}>案件队列</Text>
        <Button onClick={open}>新建案件</Button>
      </Group>

      <Card shadow="sm" padding="lg" radius="md" withBorder>
        <Table striped highlightOnHover>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>案件编号</Table.Th>
              <Table.Th>线索别名</Table.Th>
              <Table.Th>区域</Table.Th>
              <Table.Th>产品线</Table.Th>
              <Table.Th>开案人</Table.Th>
              <Table.Th>当前阶段</Table.Th>
              <Table.Th>创建时间</Table.Th>
              <Table.Th>操作</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {data?.list.map((case_) => (
              <Table.Tr
                key={case_.id}
                style={{ cursor: 'pointer' }}
                onClick={() => navigate(`/cases/${case_.id}`)}
              >
                <Table.Td>{case_.caseNo}</Table.Td>
                <Table.Td>{case_.leadAlias}</Table.Td>
                <Table.Td>{case_.region}</Table.Td>
                <Table.Td>{case_.productLine}</Table.Td>
                <Table.Td>{case_.openedBy}</Table.Td>
                <Table.Td><StageBadge stage={case_.currentStage} /></Table.Td>
                <Table.Td>{formatDate(case_.createdAt)}</Table.Td>
                <Table.Td>
                  <Button size="xs" variant="light" onClick={(e) => {
                    e.stopPropagation()
                    navigate(`/cases/${case_.id}`)
                  }}>
                    查看
                  </Button>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>

        <Group justify="center" mt="md">
          <Pagination
            total={data?.totalPage || 1}
            page={page}
            onChange={setPage}
          />
        </Group>
      </Card>

      <Modal opened={opened} onClose={close} title="新建案件">
        <Stack gap="md">
          <TextInput
            label="案件编号"
            placeholder="输入案件编号"
            value={formData.caseNo}
            onChange={(e) => setFormData({ ...formData, caseNo: e.target.value })}
          />
          <TextInput
            label="线索别名"
            placeholder="输入线索别名"
            value={formData.leadAlias}
            onChange={(e) => setFormData({ ...formData, leadAlias: e.target.value })}
          />
          <Select
            label="区域"
            placeholder="选择区域"
            data={[
              { value: 'CN-NORTH', label: '华北' },
              { value: 'CN-SOUTH', label: '华南' },
              { value: 'CN-EAST', label: '华东' },
              { value: 'CN-WEST', label: '华西' },
            ]}
            value={formData.region}
            onChange={(value) => setFormData({ ...formData, region: value || '' })}
          />
          <TextInput
            label="产品线"
            placeholder="输入产品线"
            value={formData.productLine}
            onChange={(e) => setFormData({ ...formData, productLine: e.target.value })}
          />
          <TextInput
            label="开案人"
            placeholder="输入开案人"
            value={formData.openedBy}
            onChange={(e) => setFormData({ ...formData, openedBy: e.target.value })}
          />
          <Button onClick={handleCreate}>创建</Button>
        </Stack>
      </Modal>
    </div>
  )
}

export default CaseQueue
