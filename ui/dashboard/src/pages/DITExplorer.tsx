import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '../api';

export default function DITExplorer() {
  const [selectedDIT, setSelectedDIT] = useState<string | null>(null);
  const [filter, setFilter] = useState({ type: '', search: '' });

  const { data: dits } = useQuery({
    queryKey: ['dits', filter],
    queryFn: () => api.getDITs(filter),
  });

  const mockDITs = [
    {
      did: 'did:intent:job:jenkins-build-42',
      type: 'jenkins-job',
      pipelineName: 'backend-deploy',
      codeHash: 'sha256:abc123...',
      recentActions: 12,
      lastAttestation: '2 min ago',
      riskLevel: 'low',
    },
    {
      did: 'did:intent:pod:api-server-7d6f8',
      type: 'k8s-pod',
      pipelineName: 'api-server',
      codeHash: 'sha256:def456...',
      recentActions: 45,
      lastAttestation: '5 min ago',
      riskLevel: 'medium',
    },
  ];

  const displayData = dits || mockDITs;

  return (
    <div>
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold">Digital Identity Twins</h1>
        <div className="flex gap-4">
          <input
            type="text"
            placeholder="Search by DID..."
            className="px-4 py-2 border rounded-lg"
            value={filter.search}
            onChange={(e) => setFilter({ ...filter, search: e.target.value })}
          />
          <select
            className="px-4 py-2 border rounded-lg"
            value={filter.type}
            onChange={(e) => setFilter({ ...filter, type: e.target.value })}
          >
            <option value="">All Types</option>
            <option value="jenkins-job">Jenkins Jobs</option>
            <option value="k8s-pod">K8s Pods</option>
            <option value="github-action">GitHub Actions</option>
          </select>
        </div>
      </div>

      <div className="grid grid-cols-3 gap-6">
        <div className="col-span-1 space-y-3">
          {displayData.map((dit: any) => (
            <div
              key={dit.did}
              className={`bg-white rounded-lg shadow p-4 cursor-pointer transition-all ${
                selectedDIT === dit.did ? 'ring-2 ring-primary-500' : 'hover:shadow-md'
              }`}
              onClick={() => setSelectedDIT(dit.did)}
            >
              <div className="flex items-center justify-between mb-2">
                <TypeBadge type={dit.type} />
                <RiskBadge level={dit.riskLevel} />
              </div>
              <p className="font-mono text-sm text-gray-600 truncate">{dit.did}</p>
              <p className="font-medium mt-1">{dit.pipelineName}</p>
              <div className="flex justify-between mt-2 text-xs text-gray-500">
                <span>{dit.recentActions} recent actions</span>
                <span>{dit.lastAttestation}</span>
              </div>
            </div>
          ))}
        </div>

        <div className="col-span-2">
          {selectedDIT ? (
            <DITDetails did={selectedDIT} />
          ) : (
            <div className="bg-white rounded-lg shadow p-12 text-center text-gray-500">
              Select a DIT to view details
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

function DITDetails({ did }: { did: string }) {
  const mockDetails = {
    did,
    type: 'jenkins-job',
    identity: {
      codeHash: 'sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855',
      pipelineName: 'backend-deploy',
      triggerUser: 'ci-bot',
      repoUrl: 'https://github.com/org/repo',
      branch: 'main',
    },
    behavior: {
      recentActions: [
        { timestamp: '10:00:00', type: 'build-start', outcome: 'success' },
        { timestamp: '10:00:15', type: 'secret-request', target: 'db-creds', outcome: 'success' },
        { timestamp: '10:01:00', type: 'build-end', outcome: 'success' },
      ],
      resourceTargets: [
        { resourceId: 'arn:aws:secretsmanager:us-east-1:123:secret/db-creds', accessCount: 42 },
        { resourceId: 'arn:aws:secretsmanager:us-east-1:123:secret/api-key', accessCount: 15 },
      ],
      anomalyScore: 0.12,
      riskLevel: 'low',
    },
    metadata: {
      created: '2026-02-20T08:00:00Z',
      updated: '2026-02-25T10:01:00Z',
      attestationCount: 156,
      owners: ['team-backend'],
    },
  };

  return (
    <div className="bg-white rounded-lg shadow">
      <div className="p-6 border-b">
        <div className="flex items-center justify-between">
          <div>
            <p className="font-mono text-sm text-gray-500">{mockDetails.did}</p>
            <h2 className="text-xl font-bold mt-1">{mockDetails.identity.pipelineName}</h2>
          </div>
          <div className="flex gap-2">
            <TypeBadge type={mockDetails.type} />
            <RiskBadge level={mockDetails.behavior.riskLevel} />
          </div>
        </div>
      </div>

      <div className="p-6 grid grid-cols-2 gap-6">
        <div>
          <h3 className="font-semibold mb-3">Identity</h3>
          <dl className="space-y-2 text-sm">
            <div className="flex justify-between">
              <dt className="text-gray-500">Code Hash</dt>
              <dd className="font-mono truncate max-w-xs">{mockDetails.identity.codeHash}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-gray-500">Repository</dt>
              <dd>{mockDetails.identity.repoUrl}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-gray-500">Branch</dt>
              <dd>{mockDetails.identity.branch}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-gray-500">Trigger User</dt>
              <dd>{mockDetails.identity.triggerUser}</dd>
            </div>
          </dl>
        </div>

        <div>
          <h3 className="font-semibold mb-3">Behavior Metrics</h3>
          <dl className="space-y-2 text-sm">
            <div className="flex justify-between">
              <dt className="text-gray-500">Anomaly Score</dt>
              <dd>
                <AnomalyMeter value={mockDetails.behavior.anomalyScore} />
              </dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-gray-500">Total Attestations</dt>
              <dd>{mockDetails.metadata.attestationCount}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-gray-500">Last Updated</dt>
              <dd>{new Date(mockDetails.metadata.updated).toLocaleString()}</dd>
            </div>
          </dl>
        </div>
      </div>

      <div className="p-6 border-t">
        <h3 className="font-semibold mb-3">Recent Actions</h3>
        <div className="space-y-2">
          {mockDetails.behavior.recentActions.map((action, i) => (
            <div key={i} className="flex items-center justify-between text-sm p-2 bg-gray-50 rounded">
              <span className="text-gray-500">{action.timestamp}</span>
              <span className="font-medium">{action.type}</span>
              {action.target && <span className="text-gray-500">{action.target}</span>}
              <OutcomeBadge outcome={action.outcome} />
            </div>
          ))}
        </div>
      </div>

      <div className="p-6 border-t">
        <h3 className="font-semibold mb-3">Resource Targets</h3>
        <div className="space-y-2">
          {mockDetails.behavior.resourceTargets.map((target, i) => (
            <div key={i} className="flex items-center justify-between text-sm p-2 bg-gray-50 rounded">
              <span className="font-mono text-xs">{target.resourceId}</span>
              <span className="text-gray-500">{target.accessCount} accesses</span>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

function TypeBadge({ type }: { type: string }) {
  const colors: Record<string, string> = {
    'jenkins-job': 'bg-blue-100 text-blue-800',
    'k8s-pod': 'bg-purple-100 text-purple-800',
    'github-action': 'bg-gray-100 text-gray-800',
  };

  return (
    <span className={`px-2 py-1 rounded text-xs font-medium ${colors[type] || 'bg-gray-100'}`}>
      {type}
    </span>
  );
}

function RiskBadge({ level }: { level: string }) {
  const colors: Record<string, string> = {
    low: 'bg-green-100 text-green-800',
    medium: 'bg-yellow-100 text-yellow-800',
    high: 'bg-orange-100 text-orange-800',
    critical: 'bg-red-100 text-red-800',
  };

  return (
    <span className={`px-2 py-1 rounded text-xs font-medium ${colors[level] || 'bg-gray-100'}`}>
      {level} risk
    </span>
  );
}

function OutcomeBadge({ outcome }: { outcome: string }) {
  const colors: Record<string, string> = {
    success: 'text-green-600',
    failure: 'text-red-600',
    denied: 'text-orange-600',
    pending: 'text-gray-600',
  };

  return <span className={`${colors[outcome] || 'text-gray-600'}`}>{outcome}</span>;
}

function AnomalyMeter({ value }: { value: number }) {
  const percentage = Math.round(value * 100);
  const color = value <= 0.3 ? 'bg-green-500' : value <= 0.6 ? 'bg-yellow-500' : 'bg-red-500';

  return (
    <div className="flex items-center gap-2">
      <div className="w-20 h-2 bg-gray-200 rounded-full">
        <div className={`h-full rounded-full ${color}`} style={{ width: `${percentage}%` }} />
      </div>
      <span>{percentage}%</span>
    </div>
  );
}
