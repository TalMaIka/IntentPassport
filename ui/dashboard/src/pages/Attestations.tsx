import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '../api';

export default function Attestations() {
  const [filter, setFilter] = useState({ action: '', search: '' });

  const { data: attestations, isLoading } = useQuery({
    queryKey: ['attestations', filter],
    queryFn: () => api.getAttestations(filter),
  });

  const mockData = [
    {
      id: 'urn:uuid:abc123-def456-ghi789',
      subjectDid: 'did:intent:job:jenkins-build-42',
      action: 'read',
      confidence: 0.94,
      topSignals: ['pipeline-history', 'code-hash-match', 'time-pattern'],
      resources: ['arn:aws:secretsmanager:us-east-1:123:secret/db-creds'],
      permissions: ['secretsmanager:GetSecretValue'],
      issuedAt: '2026-02-25T10:00:00Z',
      expiresAt: '2026-02-25T10:01:00Z',
      revoked: false,
    },
    {
      id: 'urn:uuid:jkl012-mno345-pqr678',
      subjectDid: 'did:intent:pod:api-server-7d6f8',
      action: 'write',
      confidence: 0.87,
      topSignals: ['new-resource-target', 'business-hours'],
      resources: ['arn:aws:secretsmanager:us-east-1:123:secret/api-key'],
      permissions: ['secretsmanager:PutSecretValue'],
      issuedAt: '2026-02-25T09:55:00Z',
      expiresAt: '2026-02-25T09:56:00Z',
      revoked: false,
    },
  ];

  const displayData = attestations || mockData;

  return (
    <div>
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold">Attestations</h1>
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
            value={filter.action}
            onChange={(e) => setFilter({ ...filter, action: e.target.value })}
          >
            <option value="">All Actions</option>
            <option value="read">Read</option>
            <option value="write">Write</option>
            <option value="execute">Execute</option>
            <option value="admin">Admin</option>
          </select>
        </div>
      </div>

      {isLoading ? (
        <div className="text-center py-12">Loading...</div>
      ) : (
        <div className="space-y-4">
          {displayData.map((att: any) => (
            <AttestationCard key={att.id} attestation={att} />
          ))}
        </div>
      )}
    </div>
  );
}

function AttestationCard({ attestation }: { attestation: any }) {
  const [expanded, setExpanded] = useState(false);

  return (
    <div className="bg-white rounded-lg shadow">
      <div
        className="p-4 cursor-pointer hover:bg-gray-50"
        onClick={() => setExpanded(!expanded)}
      >
        <div className="flex items-center justify-between">
          <div>
            <p className="font-mono text-sm text-gray-600">{attestation.id}</p>
            <p className="font-medium mt-1">{attestation.subjectDid}</p>
          </div>
          <div className="flex items-center gap-6">
            <ActionBadge action={attestation.action} />
            <ConfidenceMeter value={attestation.confidence} />
            <StatusBadge revoked={attestation.revoked} expired={new Date(attestation.expiresAt) < new Date()} />
            <span className="text-gray-400">{expanded ? '▲' : '▼'}</span>
          </div>
        </div>
      </div>

      {expanded && (
        <div className="p-4 border-t bg-gray-50">
          <div className="grid grid-cols-2 gap-6">
            <div>
              <h4 className="font-medium text-sm text-gray-500 mb-2">Top Signals</h4>
              <div className="flex flex-wrap gap-2">
                {attestation.topSignals.map((signal: string) => (
                  <span
                    key={signal}
                    className="px-2 py-1 bg-blue-100 text-blue-800 rounded text-xs"
                  >
                    {signal}
                  </span>
                ))}
              </div>
            </div>
            <div>
              <h4 className="font-medium text-sm text-gray-500 mb-2">Resources</h4>
              <div className="space-y-1">
                {attestation.resources.map((resource: string) => (
                  <p key={resource} className="font-mono text-xs text-gray-700">{resource}</p>
                ))}
              </div>
            </div>
            <div>
              <h4 className="font-medium text-sm text-gray-500 mb-2">Permissions</h4>
              <div className="flex flex-wrap gap-2">
                {attestation.permissions.map((perm: string) => (
                  <span
                    key={perm}
                    className="px-2 py-1 bg-gray-100 text-gray-800 rounded text-xs font-mono"
                  >
                    {perm}
                  </span>
                ))}
              </div>
            </div>
            <div>
              <h4 className="font-medium text-sm text-gray-500 mb-2">Validity</h4>
              <p className="text-sm">
                <span className="text-gray-500">From:</span> {new Date(attestation.issuedAt).toLocaleString()}
              </p>
              <p className="text-sm">
                <span className="text-gray-500">Until:</span> {new Date(attestation.expiresAt).toLocaleString()}
              </p>
            </div>
          </div>
          <div className="mt-4 flex gap-2">
            <button className="px-3 py-1 bg-red-100 text-red-700 rounded text-sm hover:bg-red-200">
              Revoke
            </button>
            <button className="px-3 py-1 bg-gray-100 text-gray-700 rounded text-sm hover:bg-gray-200">
              Mark as False Positive
            </button>
            <button className="px-3 py-1 bg-gray-100 text-gray-700 rounded text-sm hover:bg-gray-200">
              View Full Credential
            </button>
          </div>
        </div>
      )}
    </div>
  );
}

function ActionBadge({ action }: { action: string }) {
  const colors: Record<string, string> = {
    read: 'bg-green-100 text-green-800',
    write: 'bg-yellow-100 text-yellow-800',
    execute: 'bg-blue-100 text-blue-800',
    delete: 'bg-orange-100 text-orange-800',
    admin: 'bg-red-100 text-red-800',
  };

  return (
    <span className={`px-3 py-1 rounded-full text-xs font-medium ${colors[action] || 'bg-gray-100'}`}>
      {action.toUpperCase()}
    </span>
  );
}

function ConfidenceMeter({ value }: { value: number }) {
  const percentage = Math.round(value * 100);
  const color = value >= 0.9 ? 'bg-green-500' : value >= 0.7 ? 'bg-yellow-500' : 'bg-red-500';

  return (
    <div className="w-24">
      <div className="flex justify-between text-xs mb-1">
        <span>Confidence</span>
        <span>{percentage}%</span>
      </div>
      <div className="h-2 bg-gray-200 rounded-full">
        <div className={`h-full rounded-full ${color}`} style={{ width: `${percentage}%` }} />
      </div>
    </div>
  );
}

function StatusBadge({ revoked, expired }: { revoked: boolean; expired: boolean }) {
  if (revoked) {
    return <span className="px-2 py-1 bg-red-100 text-red-800 rounded text-xs">Revoked</span>;
  }
  if (expired) {
    return <span className="px-2 py-1 bg-gray-100 text-gray-800 rounded text-xs">Expired</span>;
  }
  return <span className="px-2 py-1 bg-green-100 text-green-800 rounded text-xs">Valid</span>;
}
