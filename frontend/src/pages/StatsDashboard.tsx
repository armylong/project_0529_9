import { useState, useEffect } from 'react'
import { Card, Text, Group, Stack, Grid, Loader, Progress } from '@mantine/core'
import { statsApi } from '../api/stats'
import { IconUsers, IconScale, IconCheck, IconFileText } from '@tabler/icons-react'

function StatsDashboard() {
  const [stats, setStats] = useState<{
    totalCases: number
    pendingCases: number
    completedCases: number
    totalRulings: number
  } | null>(null)
  const [regionStats, setRegionStats] = useState<Array<{ region: string; count: number }>>([])
  const [stageStats, setStageStats] = useState<Array<{ currentStage: string; count: number }>>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<Error | null>(null)

  useEffect(() => {
    const fetchStats = async () => {
      try {
        setLoading(true)
        const [dashboardRes, regionRes, stageRes] = await Promise.all([
          statsApi.dashboard(),
          statsApi.byRegion(),
          statsApi.byStage(),
        ])
        
        setStats(dashboardRes.data as any)
        setRegionStats(regionRes.data as any)
        setStageStats(stageRes.data as any)
      } catch (err) {
        setError(err as Error)
      } finally {
        setLoading(false)
      }
    }

    fetchStats()
  }, [])

  if (loading) return <Loader />
  if (error) return <Text c="red">加载失败: {error.message}</Text>

  return (
    <div>
      <Text size="xl" fw={700} mb="md">统计看板</Text>

      <Grid mb="md">
        <Grid.Col span={3}>
          <Card shadow="sm" padding="lg" radius="md" withBorder>
            <Group justify="space-between">
              <Text size="sm" c="dimmed">总案件数</Text>
              <IconUsers size={20} />
            </Group>
            <Text size="xl" fw={700} mt="md">{stats?.totalCases || 0}</Text>
          </Card>
        </Grid.Col>

        <Grid.Col span={3}>
          <Card shadow="sm" padding="lg" radius="md" withBorder>
            <Group justify="space-between">
              <Text size="sm" c="dimmed">待处理案件</Text>
              <IconScale size={20} />
            </Group>
            <Text size="xl" fw={700} mt="md">{stats?.pendingCases || 0}</Text>
          </Card>
        </Grid.Col>

        <Grid.Col span={3}>
          <Card shadow="sm" padding="lg" radius="md" withBorder>
            <Group justify="space-between">
              <Text size="sm" c="dimmed">已裁定案件</Text>
              <IconCheck size={20} />
            </Group>
            <Text size="xl" fw={700} mt="md">{stats?.completedCases || 0}</Text>
          </Card>
        </Grid.Col>

        <Grid.Col span={3}>
          <Card shadow="sm" padding="lg" radius="md" withBorder>
            <Group justify="space-between">
              <Text size="sm" c="dimmed">总裁定数</Text>
              <IconFileText size={20} />
            </Group>
            <Text size="xl" fw={700} mt="md">{stats?.totalRulings || 0}</Text>
          </Card>
        </Grid.Col>
      </Grid>

      <Grid>
        <Grid.Col span={6}>
          <Card shadow="sm" padding="lg" radius="md" withBorder>
            <Text fw={500} mb="md">按区域分布</Text>
            <Stack gap="sm">
              {regionStats.map((item) => (
                <div key={item.region}>
                  <Group justify="space-between" mb={5}>
                    <Text size="sm">{item.region}</Text>
                    <Text size="sm" fw={500}>{item.count}</Text>
                  </Group>
                  <Progress
                    value={(item.count / (stats?.totalCases || 1)) * 100}
                    size="sm"
                    color="blue"
                  />
                </div>
              ))}
            </Stack>
          </Card>
        </Grid.Col>

        <Grid.Col span={6}>
          <Card shadow="sm" padding="lg" radius="md" withBorder>
            <Text fw={500} mb="md">按阶段分布</Text>
            <Stack gap="sm">
              {stageStats.map((item) => (
                <div key={item.currentStage}>
                  <Group justify="space-between" mb={5}>
                    <Text size="sm">{item.currentStage}</Text>
                    <Text size="sm" fw={500}>{item.count}</Text>
                  </Group>
                  <Progress
                    value={(item.count / (stats?.totalCases || 1)) * 100}
                    size="sm"
                    color="violet"
                  />
                </div>
              ))}
            </Stack>
          </Card>
        </Grid.Col>
      </Grid>
    </div>
  )
}

export default StatsDashboard
