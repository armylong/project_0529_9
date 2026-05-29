import { useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { Card, Text, Group, Stack, TextInput, Textarea, Select, Button, Loader, Alert, Modal } from '@mantine/core'
import { useCase } from '../hooks/useCase'
import { rulingApi } from '../api/rulings'

function RulingDraft() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { data: case_, loading, error } = useCase(Number(id))
  const [formData, setFormData] = useState({
    rulingNo: '',
    ownerType: '',
    ownerName: '',
    reasonNarrative: '',
  })
  const [submitting, setSubmitting] = useState(false)
  const [confirming, setConfirming] = useState(false)
  const [rulingId, setRulingId] = useState<number | null>(null)
  const [confirmOpened, setConfirmOpened] = useState(false)

  const handleCreate = async () => {
    if (!case_) return
    
    setSubmitting(true)
    try {
      const response = await rulingApi.create({
        ...formData,
        caseNo: case_.caseNo,
      })
      setRulingId((response.data as any).id)
    } catch (err) {
      console.error('Failed to create ruling:', err)
    } finally {
      setSubmitting(false)
    }
  }

  const handleConfirm = async () => {
    if (!rulingId) return
    
    setConfirming(true)
    try {
      await rulingApi.confirm(rulingId)
      setConfirmOpened(false)
      navigate(`/cases/${id}`)
    } catch (err) {
      console.error('Failed to confirm ruling:', err)
    } finally {
      setConfirming(false)
    }
  }

  if (loading) return <Loader />
  if (error) return <Text c="red">加载失败: {error.message}</Text>
  if (!case_) return <Text>案件不存在</Text>

  return (
    <div>
      <Group justify="space-between" mb="md">
        <Text size="xl" fw={700}>裁定草稿</Text>
      </Group>

      <Alert color="orange" mb="md">
        裁定确认会冻结证据和评分快照，此操作不可逆
      </Alert>

      <Card shadow="sm" padding="lg" radius="md" withBorder>
        <Stack gap="md">
          <Text fw={500}>案件信息</Text>
          <Group>
            <Text size="sm" c="dimmed">案件编号:</Text>
            <Text size="sm">{case_.caseNo}</Text>
          </Group>
          <Group>
            <Text size="sm" c="dimmed">线索别名:</Text>
            <Text size="sm">{case_.leadAlias}</Text>
          </Group>
        </Stack>
      </Card>

      <Card shadow="sm" padding="lg" radius="md" withBorder mt="md">
        <Stack gap="md">
          <Text fw={500}>裁定信息</Text>
          <TextInput
            label="裁定编号"
            placeholder="输入裁定编号"
            value={formData.rulingNo}
            onChange={(e) => setFormData({ ...formData, rulingNo: e.target.value })}
          />
          <Select
            label="归属方类型"
            placeholder="选择归属方类型"
            data={[
              { value: '合作伙伴', label: '合作伙伴' },
              { value: '直销', label: '直销' },
              { value: '其他', label: '其他' },
            ]}
            value={formData.ownerType}
            onChange={(value) => setFormData({ ...formData, ownerType: value || '' })}
          />
          <TextInput
            label="归属方名称"
            placeholder="输入归属方名称"
            value={formData.ownerName}
            onChange={(e) => setFormData({ ...formData, ownerName: e.target.value })}
          />
          <Textarea
            label="裁定原因"
            placeholder="输入裁定原因"
            rows={4}
            value={formData.reasonNarrative}
            onChange={(e) => setFormData({ ...formData, reasonNarrative: e.target.value })}
          />
          
          <Group justify="space-between">
            <Button
              onClick={handleCreate}
              loading={submitting}
              disabled={!formData.rulingNo || !formData.ownerType || !formData.ownerName}
            >
              创建草稿
            </Button>
            
            {rulingId && (
              <Button
                color="red"
                onClick={() => setConfirmOpened(true)}
              >
                确认裁定
              </Button>
            )}
          </Group>
        </Stack>
      </Card>

      <Modal
        opened={confirmOpened}
        onClose={() => setConfirmOpened(false)}
        title="确认裁定"
      >
        <Stack gap="md">
          <Text>确认裁定将冻结所有证据和评分快照，此操作不可撤销。</Text>
          <Text>确定要继续吗？</Text>
          <Group justify="flex-end">
            <Button variant="light" onClick={() => setConfirmOpened(false)}>
              取消
            </Button>
            <Button color="red" onClick={handleConfirm} loading={confirming}>
              确认
            </Button>
          </Group>
        </Stack>
      </Modal>
    </div>
  )
}

export default RulingDraft
