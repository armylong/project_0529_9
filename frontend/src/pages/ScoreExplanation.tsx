import { useState } from 'react'
import { useParams } from 'react-router-dom'
import { Card, Text, Group, Stack, Select, Button, Loader, Alert } from '@mantine/core'
import { useScoreExplanation } from '../hooks/useScoreExplanation'
import { useRuleVersions } from '../hooks/useRuleVersions'
import { scoreApi } from '../api/scores'
import ScoreCard from '../components/ScoreCard'

function ScoreExplanationPage() {
  const { id } = useParams<{ id: string }>()
  const [selectedRuleVersion, setSelectedRuleVersion] = useState<string>('')
  const { data: score, loading, error } = useScoreExplanation(id || '')
  const { data: ruleVersions } = useRuleVersions(1, 100)
  const [recalculating, setRecalculating] = useState(false)

  const handleRecalculate = async () => {
    if (!selectedRuleVersion || !id) return
    
    setRecalculating(true)
    try {
      await scoreApi.recalculate(id, selectedRuleVersion)
      window.location.reload()
    } catch (err) {
      console.error('Failed to recalculate:', err)
    } finally {
      setRecalculating(false)
    }
  }

  if (loading) return <Loader />
  if (error) return <Text c="red">加载失败: {error.message}</Text>

  return (
    <div>
      <Group justify="space-between" mb="md">
        <Text size="xl" fw={700}>评分解释</Text>
      </Group>

      <Alert color="blue" mb="md">
        切换规则版本会影响评分解释、补证任务和统计看板
      </Alert>

      <Card shadow="sm" padding="lg" radius="md" withBorder mb="md">
        <Stack gap="md">
          <Text fw={500}>规则版本选择</Text>
          <Group>
            <Select
              placeholder="选择规则版本"
              data={ruleVersions?.list.map(rv => ({
                value: rv.ruleVersionNo,
                label: `${rv.ruleVersionNo} - ${rv.region}`,
              })) || []}
              value={selectedRuleVersion}
              onChange={(value) => setSelectedRuleVersion(value || '')}
              style={{ flex: 1 }}
            />
            <Button
              onClick={handleRecalculate}
              loading={recalculating}
              disabled={!selectedRuleVersion}
            >
              重新计算
            </Button>
          </Group>
        </Stack>
      </Card>

      {score && <ScoreCard score={score} />}
    </div>
  )
}

export default ScoreExplanationPage
