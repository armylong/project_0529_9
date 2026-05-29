import { NavLink } from 'react-router-dom'
import { Stack, Button, Group } from '@mantine/core'
import { IconList, IconScale, IconClipboardCheck, IconChartBar, IconFileText } from '@tabler/icons-react'

function Navbar() {
  return (
    <Stack gap="xs">
      <Button
        component={NavLink}
        to="/cases"
        variant="subtle"
        leftSection={<IconList size={18} />}
        style={{ justifyContent: 'flex-start' }}
      >
        案件队列
      </Button>
      
      <Button
        component={NavLink}
        to="/tasks"
        variant="subtle"
        leftSection={<IconClipboardCheck size={18} />}
        style={{ justifyContent: 'flex-start' }}
      >
        补证任务
      </Button>
      
      <Button
        component={NavLink}
        to="/stats"
        variant="subtle"
        leftSection={<IconChartBar size={18} />}
        style={{ justifyContent: 'flex-start' }}
      >
        统计看板
      </Button>
    </Stack>
  )
}

export default Navbar
