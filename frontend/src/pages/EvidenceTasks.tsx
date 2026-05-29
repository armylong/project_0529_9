import { useState, useEffect } from 'react'
import { Card, Text, Group, Stack, Badge, Button, Loader, Table } from '@mantine/core'
import { taskApi } from '../api/tasks'
import { EvidenceTask } from '../types'
import { formatDate, getPriorityColor } from '../utils/format'

function EvidenceTasks() {
  const [tasks, setTasks] = useState<EvidenceTask[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<Error | null>(null)

  useEffect(() => {
    const fetchTasks = async () => {
      try {
        setLoading(true)
        const response = await taskApi.list()
        setTasks(response.data as EvidenceTask[])
      } catch (err) {
        setError(err as Error)
      } finally {
        setLoading(false)
      }
    }

    fetchTasks()
  }, [])

  const handleComplete = async (taskId: number) => {
    try {
      await taskApi.complete(taskId)
      setTasks(tasks.filter(t => t.id !== taskId))
    } catch (err) {
      console.error('Failed to complete task:', err)
    }
  }

  if (loading) return <Loader />
  if (error) return <Text c="red">加载失败: {error.message}</Text>

  return (
    <div>
      <Group justify="space-between" mb="md">
        <Text size="xl" fw={700}>补证任务</Text>
      </Group>

      <Card shadow="sm" padding="lg" radius="md" withBorder>
        <Table striped highlightOnHover>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>任务编号</Table.Th>
              <Table.Th>案件编号</Table.Th>
              <Table.Th>任务类型</Table.Th>
              <Table.Th>描述</Table.Th>
              <Table.Th>优先级</Table.Th>
              <Table.Th>截止日期</Table.Th>
              <Table.Th>负责人</Table.Th>
              <Table.Th>操作</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {tasks.map((task) => (
              <Table.Tr key={task.id}>
                <Table.Td>{task.taskNo}</Table.Td>
                <Table.Td>{task.caseNo}</Table.Td>
                <Table.Td>{task.taskType}</Table.Td>
                <Table.Td>{task.description}</Table.Td>
                <Table.Td>
                  <Badge color={getPriorityColor(task.priority)}>
                    {task.priority}
                  </Badge>
                </Table.Td>
                <Table.Td>{formatDate(task.dueDate, 'YYYY-MM-DD')}</Table.Td>
                <Table.Td>{task.assignedTo}</Table.Td>
                <Table.Td>
                  <Button
                    size="xs"
                    color="green"
                    onClick={() => handleComplete(task.id)}
                  >
                    完成
                  </Button>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>

        {tasks.length === 0 && (
          <Text ta="center" c="dimmed" mt="md">
            暂无待处理的补证任务
          </Text>
        )}
      </Card>
    </div>
  )
}

export default EvidenceTasks
