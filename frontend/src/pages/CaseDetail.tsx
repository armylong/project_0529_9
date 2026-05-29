import { useParams, useNavigate } from 'react-router-dom'
import { Card, Text, Group, Stack, Button, Grid, Loader, Tabs } from '@mantine/core'
import { useCase } from '../hooks/useCase'
import { formatDate } from '../utils/format'
import StageBadge from '../components/StageBadge'
import TimelineView from '../components/TimelineView'
import ScoreCard from '../components/ScoreCard'
import RulingCard from '../components/RulingCard'

function CaseDetail() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { data: case_, loading, error } = useCase(Number(id))

  if (loading) return <Loader />
  if (error) return <Text c="red">加载失败: {error.message}</Text>
  if (!case_) return <Text>案件不存在</Text>

  return (
    <div>
      <Group justify="space-between" mb="md">
        <Text size="xl" fw={700}>案件详情</Text>
        <Group>
          <Button variant="light" onClick={() => navigate(`/cases/${id}/score`)}>
            评分解释
          </Button>
          <Button variant="light" onClick={() => navigate(`/cases/${id}/ruling`)}>
            裁定草稿
          </Button>
        </Group>
      </Group>

      <Grid>
        <Grid.Col span={8}>
          <Card shadow="sm" padding="lg" radius="md" withBorder mb="md">
            <Stack gap="sm">
              <Group>
                <Text fw={500}>案件编号:</Text>
                <Text>{case_.caseNo}</Text>
              </Group>
              <Group>
                <Text fw={500}>线索别名:</Text>
                <Text>{case_.leadAlias}</Text>
              </Group>
              <Group>
                <Text fw={500}>区域:</Text>
                <Text>{case_.region}</Text>
              </Group>
              <Group>
                <Text fw={500}>产品线:</Text>
                <Text>{case_.productLine}</Text>
              </Group>
              <Group>
                <Text fw={500}>开案人:</Text>
                <Text>{case_.openedBy}</Text>
              </Group>
              <Group>
                <Text fw={500}>当前阶段:</Text>
                <StageBadge stage={case_.currentStage} />
              </Group>
              <Group>
                <Text fw={500}>创建时间:</Text>
                <Text>{formatDate(case_.createdAt)}</Text>
              </Group>
            </Stack>
          </Card>

          <Tabs defaultValue="timeline">
            <Tabs.List>
              <Tabs.Tab value="timeline">证据时间轴</Tabs.Tab>
              <Tabs.Tab value="registrations">报备记录</Tabs.Tab>
              <Tabs.Tab value="interactions">互动记录</Tabs.Tab>
            </Tabs.List>

            <Tabs.Panel value="timeline" pt="md">
              <Card shadow="sm" padding="lg" radius="md" withBorder>
                <TimelineView
                  registrations={case_.registrations || []}
                  interactions={case_.interactions || []}
                />
              </Card>
            </Tabs.Panel>

            <Tabs.Panel value="registrations" pt="md">
              <Card shadow="sm" padding="lg" radius="md" withBorder>
                <Stack gap="sm">
                  {case_.registrations?.map((reg) => (
                    <Group key={reg.id} justify="space-between">
                      <Text>{reg.partnerName}</Text>
                      <Text size="sm" c="dimmed">{formatDate(reg.registeredAt)}</Text>
                    </Group>
                  ))}
                </Stack>
              </Card>
            </Tabs.Panel>

            <Tabs.Panel value="interactions" pt="md">
              <Card shadow="sm" padding="lg" radius="md" withBorder>
                <Stack gap="sm">
                  {case_.interactions?.map((int) => (
                    <Group key={int.id} justify="space-between">
                      <Text>{int.actorName} - {int.channel}</Text>
                      <Text size="sm" c="dimmed">{formatDate(int.occurredAt)}</Text>
                    </Group>
                  ))}
                </Stack>
              </Card>
            </Tabs.Panel>
          </Tabs>
        </Grid.Col>

        <Grid.Col span={4}>
          <ScoreCard score={{
            id: 1,
            scoreExplainNo: 'SE001',
            caseNo: case_.caseNo,
            ruleVersionNo: 'RV001',
            registrationScore: 85,
            interactionScore: 90,
            territoryScore: 75,
            totalScore: 83,
            penaltyReason: '',
            isFrozen: false,
          }} />
        </Grid.Col>
      </Grid>
    </div>
  )
}

export default CaseDetail
