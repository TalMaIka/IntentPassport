import { useQuery } from '@tanstack/react-query';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, PieChart, Pie, Cell } from 'recharts';
import { api } from '../api';

const COLORS = ['#0ea5e9', '#22c55e', '#f59e0b', '#ef4444'];

export default function Dashboard() {
  const { data: stats } = useQuery({
    queryKey: ['dashboard-stats'],
    queryFn: api.getStats,
  });

  const { data: recentAttestations } = useQuery({
    queryKey: ['recent-attestations'],
    queryFn: () => api.getAttestations({ limit: 5 }),
  });

  const mockTimeData = [
    { time: '00:00', attestations: 45, denied: 2 },
    { time: '04:00', attestations: 12, denied: 0 },
    { time: '08:00', attestations: 89, denied: 5 },
    { time: '12:00', attestations: 156, denied: 8 },
    { time: '16:00', attestations: 134, denied: 6 },
    { time: '20:00', attestations: 67, denied: 3 },
  ];

  const actionDistribution = [
    { name: 'Read', value: 65 },
    { name: 'Write', value: 20 },
    { name: 'Execute', value: 10 },
    { name: 'Admin', value: 5 },
  ];

  return (
    <div>
      <h1 className="text-2xl font-bold mb-6">Dashboard</h1>

      <div className="grid grid-cols-4 gap-6 mb-8">
        <StatCard
          title="Total Attestations"
          value={stats?.totalAttestations || 1247}
          change="+12%"
          positive
        />
        <StatCard
          title="Active DITs"
          value={stats?.activeDITs || 89}
          change="+5"
          positive
        />
        <StatCard
          title="Avg Latency"
          value={`${stats?.avgLatency || 142}ms`}
          change="-8ms"
          positive
        />
        <StatCard
          title="Denied Requests"
          value={stats?.deniedRequests || 24}
          change="+2"
          positive={false}
        />
      </div>

      <div className="grid grid-cols-2 gap-6 mb-8">
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold mb-4">Attestations Over Time</h2>
          <ResponsiveContainer width="100%" height={300}>
            <LineChart data={mockTimeData}>
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis dataKey="time" />
              <YAxis />
              <Tooltip />
              <Line type="monotone" dataKey="attestations" stroke="#0ea5e9" strokeWidth={2} />
              <Line type="monotone" dataKey="denied" stroke="#ef4444" strokeWidth={2} />
            </LineChart>
          </ResponsiveContainer>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold mb-4">Action Distribution</h2>
          <ResponsiveContainer width="100%" height={300}>
            <PieChart>
              <Pie
                data={actionDistribution}
                cx="50%"
                cy="50%"
                innerRadius={60}
                outerRadius={100}
                dataKey="value"
                label={({ name, percent }) => `${name} ${(percent * 100).toFixed(0)}%`}
              >
                {actionDistribution.map((_, index) => (
                  <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                ))}
              </Pie>
              <Tooltip />
            </PieChart>
          </ResponsiveContainer>
        </div>
      </div>

      <div className="bg-white rounded-lg shadow">
        <div className="p-6 border-b">
          <h2 className="text-lg font-semibold">Recent Attestations</h2>
        </div>
        <div className="divide-y">
          {(recentAttestations || mockAttestations).map((att: any) => (
            <div key={att.id} className="p-4 flex items-center justify-between hover:bg-gray-50">
              <div>
                <p className="font-medium text-sm">{att.subjectDid}</p>
                <p className="text-gray-500 text-xs">{att.id}</p>
              </div>
              <div className="text-center">
                <span className={clsx(
                  'px-2 py-1 rounded text-xs font-medium',
                  att.action === 'read' && 'bg-green-100 text-green-800',
                  att.action === 'write' && 'bg-yellow-100 text-yellow-800',
                  att.action === 'admin' && 'bg-red-100 text-red-800'
                )}>
                  {att.action}
                </span>
              </div>
              <div className="text-right">
                <p className="text-sm font-medium">{(att.confidence * 100).toFixed(0)}%</p>
                <p className="text-gray-500 text-xs">confidence</p>
              </div>
              <div className="text-gray-500 text-xs">
                {att.timestamp}
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

function StatCard({ title, value, change, positive }: {
  title: string;
  value: string | number;
  change: string;
  positive: boolean;
}) {
  return (
    <div className="bg-white rounded-lg shadow p-6">
      <p className="text-gray-500 text-sm">{title}</p>
      <p className="text-3xl font-bold mt-2">{value}</p>
      <p className={clsx(
        'text-sm mt-2',
        positive ? 'text-green-600' : 'text-red-600'
      )}>
        {change} from yesterday
      </p>
    </div>
  );
}

function clsx(...classes: (string | boolean | undefined)[]) {
  return classes.filter(Boolean).join(' ');
}

const mockAttestations = [
  { id: 'urn:uuid:abc123', subjectDid: 'did:intent:job:jenkins-build-42', action: 'read', confidence: 0.94, timestamp: '2 min ago' },
  { id: 'urn:uuid:def456', subjectDid: 'did:intent:pod:api-server-7d6f8', action: 'write', confidence: 0.87, timestamp: '5 min ago' },
  { id: 'urn:uuid:ghi789', subjectDid: 'did:intent:job:deploy-prod-15', action: 'admin', confidence: 0.91, timestamp: '12 min ago' },
  { id: 'urn:uuid:jkl012', subjectDid: 'did:intent:pod:worker-batch-3', action: 'read', confidence: 0.98, timestamp: '18 min ago' },
  { id: 'urn:uuid:mno345', subjectDid: 'did:intent:job:test-runner-88', action: 'read', confidence: 0.96, timestamp: '25 min ago' },
];
