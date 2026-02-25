import { useState } from 'react';

export default function Settings() {
  const [settings, setSettings] = useState({
    defaultTtl: 60,
    maxTtl: 3600,
    confidenceThreshold: 0.7,
    autoRevoke: true,
    enableNotifications: true,
    webhookUrl: '',
  });

  const handleSave = () => {
    console.log('Saving settings:', settings);
  };

  return (
    <div>
      <h1 className="text-2xl font-bold mb-6">Settings</h1>

      <div className="max-w-2xl space-y-6">
        <section className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold mb-4">Attestation Settings</h2>
          <div className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Default TTL (seconds)
              </label>
              <input
                type="number"
                className="w-full px-3 py-2 border rounded-lg"
                value={settings.defaultTtl}
                onChange={(e) => setSettings({ ...settings, defaultTtl: parseInt(e.target.value) })}
              />
              <p className="text-xs text-gray-500 mt-1">Default time-to-live for attestations</p>
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Maximum TTL (seconds)
              </label>
              <input
                type="number"
                className="w-full px-3 py-2 border rounded-lg"
                value={settings.maxTtl}
                onChange={(e) => setSettings({ ...settings, maxTtl: parseInt(e.target.value) })}
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Confidence Threshold
              </label>
              <input
                type="range"
                min="0"
                max="1"
                step="0.05"
                className="w-full"
                value={settings.confidenceThreshold}
                onChange={(e) => setSettings({ ...settings, confidenceThreshold: parseFloat(e.target.value) })}
              />
              <div className="flex justify-between text-xs text-gray-500">
                <span>0%</span>
                <span>{Math.round(settings.confidenceThreshold * 100)}%</span>
                <span>100%</span>
              </div>
              <p className="text-xs text-gray-500 mt-1">
                Minimum confidence required to auto-approve attestations
              </p>
            </div>
          </div>
        </section>

        <section className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold mb-4">Security Settings</h2>
          <div className="space-y-4">
            <label className="flex items-center">
              <input
                type="checkbox"
                className="mr-3"
                checked={settings.autoRevoke}
                onChange={(e) => setSettings({ ...settings, autoRevoke: e.target.checked })}
              />
              <div>
                <span className="font-medium">Auto-revoke on anomaly</span>
                <p className="text-xs text-gray-500">
                  Automatically revoke attestations when anomalous behavior is detected
                </p>
              </div>
            </label>
          </div>
        </section>

        <section className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold mb-4">Notifications</h2>
          <div className="space-y-4">
            <label className="flex items-center">
              <input
                type="checkbox"
                className="mr-3"
                checked={settings.enableNotifications}
                onChange={(e) => setSettings({ ...settings, enableNotifications: e.target.checked })}
              />
              <span className="font-medium">Enable notifications</span>
            </label>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Webhook URL
              </label>
              <input
                type="url"
                className="w-full px-3 py-2 border rounded-lg"
                placeholder="https://..."
                value={settings.webhookUrl}
                onChange={(e) => setSettings({ ...settings, webhookUrl: e.target.value })}
              />
              <p className="text-xs text-gray-500 mt-1">
                Receive notifications for denied attestations and anomalies
              </p>
            </div>
          </div>
        </section>

        <div className="flex justify-end gap-4">
          <button className="px-4 py-2 border rounded-lg hover:bg-gray-50">
            Cancel
          </button>
          <button
            className="px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700"
            onClick={handleSave}
          >
            Save Settings
          </button>
        </div>
      </div>
    </div>
  );
}
