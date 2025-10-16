import { useState, useEffect } from 'react';
import { urlService, analyticsService } from '../services/api';
import type { URL, ClickTrendData, AnalyticsSummary } from '../types';
import {
  LineChart,
  Line,
  PieChart,
  Pie,
  Cell,
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
} from 'recharts';
import {
  TrendingUp,
  Link2,
  MousePointerClick,
  Calendar,
  ArrowUp,
  ArrowDown,
  Globe,
  Monitor,
  Download,
} from 'lucide-react';
import Layout from '../components/Layout';

export default function Analytics() {
  const [urls, setUrls] = useState<URL[]>([]);
  const [loading, setLoading] = useState(true);
  const [timeRange, setTimeRange] = useState<'7d' | '30d' | 'all'>('7d');
  const [trendData, setTrendData] = useState<ClickTrendData[]>([]);
  const [analyticsSummary, setAnalyticsSummary] = useState<AnalyticsSummary | null>(null);
  const [activeTab, setActiveTab] = useState<'countries' | 'cities'>('countries');

  useEffect(() => {
    fetchURLs();
    fetchTrendData();
    fetchAnalyticsSummary();
  }, [timeRange]);

  const fetchURLs = async () => {
    try {
      setLoading(true);
      const data = await urlService.getAllURLs();
      setUrls(data);
    } catch (error) {
      console.error('Failed to load URLs:', error);
    } finally {
      setLoading(false);
    }
  };

  const fetchTrendData = async () => {
    try {
      const days = timeRange === '7d' ? 7 : timeRange === '30d' ? 30 : 365;
      const data = await analyticsService.getClickTrends(days);
      setTrendData(data);
    } catch (error) {
      console.error('Failed to load trend data:', error);
    }
  };

  const fetchAnalyticsSummary = async () => {
    try {
      const data = await analyticsService.getAnalyticsSummary();
      setAnalyticsSummary(data);
    } catch (error) {
      console.error('Failed to load analytics summary:', error);
    }
  };

  // Calculate stats
  const totalUrls = urls.length;
  const totalClicks = urls.reduce((sum, url) => sum + url.clicks, 0);
  const avgClicks = totalUrls > 0 ? Math.round(totalClicks / totalUrls) : 0;

  // Top performing URLs
  const topURLs = [...urls]
    .sort((a, b) => b.clicks - a.clicks)
    .slice(0, 5);

  const pieData = [
    { name: 'With Clicks', value: urls.filter((u) => u.clicks > 0).length },
    { name: 'No Clicks', value: urls.filter((u) => u.clicks === 0).length },
  ];

  // Device data for pie chart
  const deviceData = analyticsSummary?.device_stats?.map((stat) => ({
    name: stat.device,
    value: stat.engagements,
  })) || [];

  // Referrer data for bar chart
  const referrerData = analyticsSummary?.referrer_stats?.map((stat) => ({
    name: stat.referrer,
    engagements: stat.engagements,
  })) || [];

  const COLORS = ['#6366f1', '#ec4899', '#8b5cf6', '#14b8a6', '#f59e0b'];

  // Get device color based on device type
  const getDeviceColor = (device: string) => {
    const colorMap: Record<string, string> = {
      'Desktop': '#14b8a6',
      'Mobile': '#a78bfa',
      'Tablet': '#3b82f6',
      'E-Reader': '#a3a3a3',
      'Unknown': '#fb923c',
    };
    return colorMap[device] || '#6b7280';
  };

  if (loading) {
    return (
      <Layout>
        <div className="py-6 px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-center h-96">
            <div className="inline-block w-8 h-8 border-4 border-indigo-600 border-t-transparent rounded-full animate-spin"></div>
          </div>
        </div>
      </Layout>
    );
  }

  return (
    <Layout>
      <div className="py-6 px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between mb-8">
          <div>
            <h1 className="text-3xl font-bold text-gray-900">Analytics</h1>
            <p className="mt-2 text-gray-600">Track your link performance</p>
          </div>
          <div className="mt-4 sm:mt-0">
            <select
              value={timeRange}
              onChange={(e) => setTimeRange(e.target.value as any)}
              className="px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-transparent outline-none"
            >
              <option value="7d">Last 7 days</option>
              <option value="30d">Last 30 days</option>
              <option value="all">All time</option>
            </select>
          </div>
        </div>

        {/* Key Metrics */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
          <div className="bg-white rounded-xl border border-gray-200 p-6">
            <div className="flex items-center justify-between mb-4">
              <div className="w-12 h-12 bg-indigo-100 rounded-lg flex items-center justify-center">
                <Link2 className="w-6 h-6 text-indigo-600" />
              </div>
              <span className="flex items-center text-sm font-semibold text-green-600">
                <ArrowUp className="w-4 h-4" />
                12%
              </span>
            </div>
            <p className="text-sm font-medium text-gray-600">Total Links</p>
            <p className="text-2xl font-bold text-gray-900 mt-1">{totalUrls}</p>
          </div>

          <div className="bg-white rounded-xl border border-gray-200 p-6">
            <div className="flex items-center justify-between mb-4">
              <div className="w-12 h-12 bg-green-100 rounded-lg flex items-center justify-center">
                <MousePointerClick className="w-6 h-6 text-green-600" />
              </div>
              <span className="flex items-center text-sm font-semibold text-green-600">
                <ArrowUp className="w-4 h-4" />
                24%
              </span>
            </div>
            <p className="text-sm font-medium text-gray-600">Total Clicks</p>
            <p className="text-2xl font-bold text-gray-900 mt-1">{totalClicks.toLocaleString()}</p>
          </div>

          <div className="bg-white rounded-xl border border-gray-200 p-6">
            <div className="flex items-center justify-between mb-4">
              <div className="w-12 h-12 bg-purple-100 rounded-lg flex items-center justify-center">
                <TrendingUp className="w-6 h-6 text-purple-600" />
              </div>
              <span className="flex items-center text-sm font-semibold text-red-600">
                <ArrowDown className="w-4 h-4" />
                8%
              </span>
            </div>
            <p className="text-sm font-medium text-gray-600">Avg. Clicks/Link</p>
            <p className="text-2xl font-bold text-gray-900 mt-1">{avgClicks}</p>
          </div>

          <div className="bg-white rounded-xl border border-gray-200 p-6">
            <div className="flex items-center justify-between mb-4">
              <div className="w-12 h-12 bg-orange-100 rounded-lg flex items-center justify-center">
                <Calendar className="w-6 h-6 text-orange-600" />
              </div>
              <span className="flex items-center text-sm font-semibold text-green-600">
                <ArrowUp className="w-4 h-4" />
                5%
              </span>
            </div>
            <p className="text-sm font-medium text-gray-600">Active Today</p>
            <p className="text-2xl font-bold text-gray-900 mt-1">{Math.floor(totalUrls * 0.6)}</p>
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
          {/* Click Trends */}
          <div className="bg-white rounded-xl border border-gray-200 p-6">
            <h3 className="text-lg font-semibold text-gray-900 mb-6">Click Trends</h3>
            <ResponsiveContainer width="100%" height={300}>
              <LineChart data={trendData}>
                <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
                <XAxis dataKey="date" stroke="#6b7280" style={{ fontSize: '12px' }} />
                <YAxis stroke="#6b7280" style={{ fontSize: '12px' }} />
                <Tooltip
                  contentStyle={{
                    backgroundColor: '#fff',
                    border: '1px solid #e5e7eb',
                    borderRadius: '8px',
                  }}
                />
                <Legend />
                <Line
                  type="monotone"
                  dataKey="clicks"
                  stroke="#6366f1"
                  strokeWidth={3}
                  dot={{ fill: '#6366f1', r: 4 }}
                  activeDot={{ r: 6 }}
                />
              </LineChart>
            </ResponsiveContainer>
          </div>

          {/* Link Status Distribution */}
          <div className="bg-white rounded-xl border border-gray-200 p-6">
            <h3 className="text-lg font-semibold text-gray-900 mb-6">Link Engagement</h3>
            <ResponsiveContainer width="100%" height={300}>
              <PieChart>
                <Pie
                  data={pieData}
                  cx="50%"
                  cy="50%"
                  labelLine={false}
                  label={(entry: any) => `${entry.name}: ${(entry.percent * 100).toFixed(0)}%`}
                  outerRadius={100}
                  fill="#8884d8"
                  dataKey="value"
                >
                  {pieData.map((_entry, index) => (
                    <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                  ))}
                </Pie>
                <Tooltip />
              </PieChart>
            </ResponsiveContainer>
          </div>
        </div>

        {/* Referrer Analytics */}
        <div className="bg-white rounded-xl border border-gray-200 mb-6">
          <div className="p-6 border-b border-gray-200 flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Globe className="w-5 h-5 text-gray-700" />
              <h3 className="text-lg font-semibold text-gray-900">Total Engagements by referrer</h3>
            </div>
            <button className="p-2 hover:bg-gray-100 rounded-lg transition">
              <Download className="w-4 h-4 text-gray-600" />
            </button>
          </div>
          <div className="p-6">
            {referrerData.length > 0 ? (
              <ResponsiveContainer width="100%" height={300}>
                <BarChart data={referrerData}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" vertical={false} />
                  <XAxis
                    dataKey="name"
                    stroke="#6b7280"
                    style={{ fontSize: '12px' }}
                    tickLine={false}
                  />
                  <YAxis
                    stroke="#6b7280"
                    style={{ fontSize: '12px' }}
                    tickLine={false}
                    axisLine={false}
                  />
                  <Tooltip
                    contentStyle={{
                      backgroundColor: '#fff',
                      border: '1px solid #e5e7eb',
                      borderRadius: '8px',
                    }}
                    cursor={{ fill: '#f3f4f6' }}
                  />
                  <Bar
                    dataKey="engagements"
                    fill="#14b8a6"
                    radius={[4, 4, 0, 0]}
                  />
                </BarChart>
              </ResponsiveContainer>
            ) : (
              <div className="text-center py-12 text-gray-500">No referrer data available</div>
            )}
          </div>
        </div>

        {/* Location and Device Analytics */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
          {/* Total Engagements by Location */}
          <div className="bg-white rounded-xl border border-gray-200">
            <div className="p-6 border-b border-gray-200 flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Globe className="w-5 h-5 text-gray-700" />
                <h3 className="text-lg font-semibold text-gray-900">Total Engagements by location</h3>
              </div>
              <button className="p-2 hover:bg-gray-100 rounded-lg transition">
                <Download className="w-4 h-4 text-gray-600" />
              </button>
            </div>

            {/* Tab Navigation */}
            <div className="border-b border-gray-200">
              <div className="flex">
                <button
                  onClick={() => setActiveTab('countries')}
                  className={`px-6 py-3 text-sm font-medium border-b-2 transition ${
                    activeTab === 'countries'
                      ? 'border-gray-900 text-gray-900'
                      : 'border-transparent text-gray-500 hover:text-gray-700'
                  }`}
                >
                  Countries
                </button>
                <button
                  onClick={() => setActiveTab('cities')}
                  className={`px-6 py-3 text-sm font-medium border-b-2 transition ${
                    activeTab === 'cities'
                      ? 'border-gray-900 text-gray-900'
                      : 'border-transparent text-gray-500 hover:text-gray-700'
                  }`}
                >
                  Cities
                </button>
              </div>
            </div>

            <div className="p-6">
              {activeTab === 'countries' ? (
                <div className="space-y-2">
                  {/* Table Header */}
                  <div className="grid grid-cols-4 gap-4 px-4 py-2 bg-gray-50 rounded-lg text-sm font-medium text-gray-600">
                    <div className="col-span-1">#</div>
                    <div className="col-span-1">Country</div>
                    <div className="col-span-1 text-right">Engagements</div>
                    <div className="col-span-1 text-right">%</div>
                  </div>

                  {/* Country Rows */}
                  {analyticsSummary?.location_stats?.slice(0, 10).map((stat, index) => (
                    <div
                      key={stat.country}
                      className="grid grid-cols-4 gap-4 px-4 py-3 hover:bg-gray-50 rounded-lg transition"
                    >
                      <div className="col-span-1 text-gray-900 font-medium">{index + 1}</div>
                      <div className="col-span-1 text-gray-900 font-medium">{stat.country}</div>
                      <div className="col-span-1 text-right text-gray-900">{stat.engagements}</div>
                      <div className="col-span-1 text-right text-gray-600">{stat.percentage.toFixed(1)}</div>
                    </div>
                  ))}

                  {(!analyticsSummary || !analyticsSummary.location_stats || analyticsSummary.location_stats.length === 0) && (
                    <div className="text-center py-8 text-gray-500">No location data available</div>
                  )}
                </div>
              ) : (
                <div className="space-y-2">
                  {/* Table Header */}
                  <div className="grid grid-cols-3 gap-4 px-4 py-2 bg-gray-50 rounded-lg text-sm font-medium text-gray-600">
                    <div className="col-span-1">#</div>
                    <div className="col-span-1">City</div>
                    <div className="col-span-1 text-right">Engagements</div>
                  </div>

                  {/* City Rows */}
                  {analyticsSummary?.city_stats?.slice(0, 10).map((stat, index) => (
                    <div
                      key={stat.city}
                      className="grid grid-cols-3 gap-4 px-4 py-3 hover:bg-gray-50 rounded-lg transition"
                    >
                      <div className="col-span-1 text-gray-900 font-medium">{index + 1}</div>
                      <div className="col-span-1 text-gray-900 font-medium">{stat.city}</div>
                      <div className="col-span-1 text-right text-gray-900">{stat.engagements}</div>
                    </div>
                  ))}

                  {(!analyticsSummary?.city_stats || analyticsSummary.city_stats.length === 0) && (
                    <div className="text-center py-8 text-gray-500">No city data available</div>
                  )}
                </div>
              )}

              {/* Pagination */}
              <div className="flex items-center justify-center gap-2 mt-6">
                <button className="p-2 hover:bg-gray-100 rounded-lg transition text-gray-600">
                  &lt;
                </button>
                <button className="w-8 h-8 bg-indigo-600 text-white rounded-lg font-medium">
                  1
                </button>
                <button className="w-8 h-8 hover:bg-gray-100 rounded-lg font-medium text-gray-700">
                  2
                </button>
                <button className="p-2 hover:bg-gray-100 rounded-lg transition text-gray-600">
                  &gt;
                </button>
              </div>
            </div>
          </div>

          {/* Total Engagements by Device */}
          <div className="bg-white rounded-xl border border-gray-200">
            <div className="p-6 border-b border-gray-200 flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Monitor className="w-5 h-5 text-gray-700" />
                <h3 className="text-lg font-semibold text-gray-900">Total Engagements by device</h3>
              </div>
              <button className="p-2 hover:bg-gray-100 rounded-lg transition">
                <Download className="w-4 h-4 text-gray-600" />
              </button>
            </div>

            <div className="p-6">
              <ResponsiveContainer width="100%" height={300}>
                <PieChart>
                  <Pie
                    data={deviceData}
                    cx="50%"
                    cy="50%"
                    labelLine={false}
                    innerRadius={80}
                    outerRadius={120}
                    fill="#8884d8"
                    dataKey="value"
                  >
                    {deviceData.map((entry) => (
                      <Cell key={`cell-${entry.name}`} fill={getDeviceColor(entry.name)} />
                    ))}
                  </Pie>
                  <Tooltip />
                </PieChart>
              </ResponsiveContainer>

              {/* Center text */}
              <div className="text-center -mt-48 mb-32">
                <p className="text-4xl font-bold text-gray-900">
                  {analyticsSummary?.total_engagements || 0}
                </p>
                <p className="text-sm text-gray-600">Engagements</p>
              </div>

              {/* Device Legend */}
              <div className="grid grid-cols-2 gap-4 mt-6">
                {deviceData.map((device) => (
                  <div key={device.name} className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                      <div
                        className="w-3 h-3 rounded-full"
                        style={{ backgroundColor: getDeviceColor(device.name) }}
                      />
                      <span className="text-sm text-gray-700">{device.name}</span>
                    </div>
                    <span className="text-sm font-semibold text-gray-900">{device.value}</span>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>

        {/* Top Performing Links */}
        <div className="bg-white rounded-xl border border-gray-200">
          <div className="p-6 border-b border-gray-200">
            <h3 className="text-lg font-semibold text-gray-900">Top Performing Links</h3>
          </div>
          <div className="p-6">
            {topURLs.length === 0 ? (
              <div className="text-center py-12">
                <TrendingUp className="w-12 h-12 text-gray-400 mx-auto mb-4" />
                <p className="text-gray-600">No link activity yet</p>
              </div>
            ) : (
              <div className="space-y-4">
                {topURLs.map((url, index) => (
                  <div
                    key={url.id}
                    className="flex items-center justify-between p-4 bg-gray-50 rounded-lg hover:bg-gray-100 transition"
                  >
                    <div className="flex items-center gap-4 flex-1 min-w-0">
                      <div className="flex items-center justify-center w-10 h-10 bg-indigo-100 rounded-lg font-bold text-indigo-600">
                        {index + 1}
                      </div>
                      <div className="flex-1 min-w-0">
                        <p className="font-semibold text-gray-900 truncate">{url.short_url}</p>
                        <p className="text-sm text-gray-600 truncate">{url.original_url}</p>
                      </div>
                    </div>
                    <div className="flex items-center gap-2">
                      <div className="text-right">
                        <p className="text-2xl font-bold text-gray-900">{url.clicks}</p>
                        <p className="text-xs text-gray-500">clicks</p>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      </div>
    </Layout>
  );
}
