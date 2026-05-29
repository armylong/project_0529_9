import { Timeline, Text, Badge, Group } from '@mantine/core'
import { IconPhone, IconMail, IconCalendar } from '@tabler/icons-react'
import { Registration, Interaction } from '../types'
import { formatDate } from '../utils/format'
import GradeBadge from './GradeBadge'

interface TimelineViewProps {
  registrations: Registration[]
  interactions: Interaction[]
}

function TimelineView({ registrations, interactions }: TimelineViewProps) {
  const items = [
    ...registrations.map(r => ({ type: 'registration', data: r, date: new Date(r.registeredAt) })),
    ...interactions.map(i => ({ type: 'interaction', data: i, date: new Date(i.occurredAt) })),
  ].sort((a, b) => b.date.getTime() - a.date.getTime())

  return (
    <Timeline active={-1} bulletSize={24} lineWidth={2}>
      {items.map((item, index) => {
        if (item.type === 'registration') {
          const reg = item.data as Registration
          return (
            <Timeline.Item
              key={index}
              bullet={<IconCalendar size={12} />}
              title={`报备: ${reg.partnerName}`}
            >
              <Group gap="xs">
                <Text c="dimmed" size="sm">
                  {formatDate(reg.registeredAt)}
                </Text>
                {reg.contactHashMatched && (
                  <Badge size="sm" color="green">联系人匹配</Badge>
                )}
                {reg.isFrozen && (
                  <Badge size="sm" color="red">已冻结</Badge>
                )}
              </Group>
            </Timeline.Item>
          )
        } else {
          const int = item.data as Interaction
          return (
            <Timeline.Item
              key={index}
              bullet={<IconPhone size={12} />}
              title={`互动: ${int.actorName} - ${int.channel}`}
            >
              <Group gap="xs">
                <Text c="dimmed" size="sm">
                  {formatDate(int.occurredAt)}
                </Text>
                <GradeBadge grade={int.evidenceGrade} />
                {int.isFrozen && (
                  <Badge size="sm" color="red">已冻结</Badge>
                )}
              </Group>
              <Text size="sm" c="dimmed">{int.actorOrgType}</Text>
            </Timeline.Item>
          )
        }
      })}
    </Timeline>
  )
}

export default TimelineView
