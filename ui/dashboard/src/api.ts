const BASE_URL = '/api/v1';

async function fetchJSON<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${BASE_URL}${url}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
  });

  if (!response.ok) {
    throw new Error(`API error: ${response.status}`);
  }

  return response.json();
}

export const api = {
  getStats: async () => {
    try {
      return await fetchJSON('/stats');
    } catch {
      return null;
    }
  },

  getAttestations: async (filter: { action?: string; search?: string; limit?: number }) => {
    const params = new URLSearchParams();
    if (filter.action) params.set('action', filter.action);
    if (filter.search) params.set('search', filter.search);
    if (filter.limit) params.set('limit', String(filter.limit));

    try {
      return await fetchJSON(`/attestations?${params}`);
    } catch {
      return null;
    }
  },

  getAttestation: async (id: string) => {
    return fetchJSON(`/attestations/${encodeURIComponent(id)}`);
  },

  revokeAttestation: async (id: string, reason: string) => {
    return fetchJSON('/revoke', {
      method: 'POST',
      body: JSON.stringify({ credentialId: id, reason }),
    });
  },

  getDITs: async (filter: { type?: string; search?: string }) => {
    const params = new URLSearchParams();
    if (filter.type) params.set('type', filter.type);
    if (filter.search) params.set('search', filter.search);

    try {
      return await fetchJSON(`/dits?${params}`);
    } catch {
      return null;
    }
  },

  getDIT: async (did: string) => {
    return fetchJSON(`/dits/${encodeURIComponent(did)}`);
  },

  getSettings: async () => {
    return fetchJSON('/settings');
  },

  updateSettings: async (settings: Record<string, unknown>) => {
    return fetchJSON('/settings', {
      method: 'PUT',
      body: JSON.stringify(settings),
    });
  },
};
