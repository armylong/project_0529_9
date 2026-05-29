import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { AppShell, Burger, Group, Title, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import CaseQueue from './pages/CaseQueue'
import CaseDetail from './pages/CaseDetail'
import ScoreExplanation from './pages/ScoreExplanation'
import RulingDraft from './pages/RulingDraft'
import EvidenceTasks from './pages/EvidenceTasks'
import StatsDashboard from './pages/StatsDashboard'
import Navbar from './components/Navbar'

function App() {
  const [opened, { toggle }] = useDisclosure()

  return (
    <BrowserRouter>
      <AppShell
        header={{ height: 60 }}
        navbar={{ width: 250, breakpoint: 'sm', collapsed: { mobile: !opened } }}
        padding="md"
      >
        <AppShell.Header>
          <Group h="100%" px="md" justify="space-between">
            <Group>
              <Burger opened={opened} onClick={toggle} hiddenFrom="sm" size="sm" />
              <Title order={3}>渠道归属争议处理工作台</Title>
            </Group>
            <Text size="sm" c="dimmed">v1.0.0</Text>
          </Group>
        </AppShell.Header>

        <AppShell.Navbar p="md">
          <Navbar />
        </AppShell.Navbar>

        <AppShell.Main>
          <Routes>
            <Route path="/" element={<Navigate to="/cases" replace />} />
            <Route path="/cases" element={<CaseQueue />} />
            <Route path="/cases/:id" element={<CaseDetail />} />
            <Route path="/cases/:id/score" element={<ScoreExplanation />} />
            <Route path="/cases/:id/ruling" element={<RulingDraft />} />
            <Route path="/tasks" element={<EvidenceTasks />} />
            <Route path="/stats" element={<StatsDashboard />} />
          </Routes>
        </AppShell.Main>
      </AppShell>
    </BrowserRouter>
  )
}

export default App
