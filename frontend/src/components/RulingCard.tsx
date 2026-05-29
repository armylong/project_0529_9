import { Card, Text, Badge, Group, Stack } from '@mantine/core'
import { Ruling } from '../types'
import { formatDate } from '../utils/format'

interface RulingCardProps {
  ruling: Ruling
}

function RulingCard({ ruling }: RulingCardProps) {
  return (
    <Card shadow="sm" padding="lg" radius="md" withBorder>
      <Stack gap="sm">
        <Group justify="space-between">
          <Text fw={500}>裁定记录</Text>
          {ruling.isConfirmed ? (
            <Badge color="green">已确认</Badge>
          ) : (
            <Badge color="yellow">草稿</Badge>
          )}
        </Group>
        
        <Group>
          <Text size="sm" c="dimmed">裁定编号:</Text>
          <Text size="sm">{ruling.rulingNo}</Text>
        </Group>
        
        <Group>
          <Text size="sm" c="dimmed">归属方:</Text>
          <Text size="sm">{ruling.ownerType} - {ruling.ownerName}</Text>
        </Group>
        
        <Text size="sm" c="dimmed">裁定原因:</Text>
        <Text size="sm">{ruling.reasonNarrative}</Text>
        
        {ruling.frozenScoreExplainNo && (
          <Group>
            <Text size="sm" c="dimmed">冻结评分:</Text>
            <Text size="sm">{ruling.frozenScoreExplainNo}</Text>
          </Group>
        )}
      </Stack>
    </Card>
  )
}

export default RulingCard
