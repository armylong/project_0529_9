import { Card, Text, Progress, Group, Stack } from '@mantine/core'
import { ScoreExplanation } from '../types'
import { formatScore } from '../utils/format'

interface ScoreCardProps {
  score: ScoreExplanation
}

function ScoreCard({ score }: ScoreCardProps) {
  return (
    <Card shadow="sm" padding="lg" radius="md" withBorder>
      <Stack gap="md">
        <Group justify="space-between">
          <Text fw={500}>评分详情</Text>
          {score.isFrozen && (
            <Text size="sm" c="red">已冻结</Text>
          )}
        </Group>
        
        <div>
          <Group justify="space-between" mb={5}>
            <Text size="sm">报备评分</Text>
            <Text size="sm" fw={500}>{formatScore(score.registrationScore)}</Text>
          </Group>
          <Progress value={score.registrationScore} color="blue" size="sm" />
        </div>
        
        <div>
          <Group justify="space-between" mb={5}>
            <Text size="sm">互动评分</Text>
            <Text size="sm" fw={500}>{formatScore(score.interactionScore)}</Text>
          </Group>
          <Progress value={score.interactionScore} color="green" size="sm" />
        </div>
        
        <div>
          <Group justify="space-between" mb={5}>
            <Text size="sm">区域评分</Text>
            <Text size="sm" fw={500}>{formatScore(score.territoryScore)}</Text>
          </Group>
          <Progress value={score.territoryScore} color="orange" size="sm" />
        </div>
        
        <div>
          <Group justify="space-between" mb={5}>
            <Text size="sm" fw={600}>总分</Text>
            <Text size="sm" fw={600}>{formatScore(score.totalScore)}</Text>
          </Group>
          <Progress value={score.totalScore} color="violet" size="lg" />
        </div>
        
        {score.penaltyReason && (
          <Text size="sm" c="red">扣分原因: {score.penaltyReason}</Text>
        )}
      </Stack>
    </Card>
  )
}

export default ScoreCard
