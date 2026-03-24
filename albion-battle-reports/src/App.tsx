/**
 * @license
 * SPDX-License-Identifier: Apache-2.0
 */

import React, { useState } from 'react';
import { Search, Loader2, Swords, Shield, Target, Users, TrendingUp } from 'lucide-react';
import { PieChart, Pie, Cell, Tooltip, ResponsiveContainer, Legend } from 'recharts';
import { AvalonBattlePerformance, PlayerBattleSummary } from './types';
import { cn } from './lib/utils';

// Helper to format weapon names
const formatWeaponName = (type?: string) => {
  if (!type) return 'Unknown';
  // E.g., T8_MAIN_SWORD -> T8 Sword
  const parts = type.split('_');
  if (parts.length >= 3) {
    return `${parts[0]} ${parts.slice(2).join(' ')}`;
  }
  return type;
};

// Helper to calculate KD
const calcKD = (kills: number, deaths: number) => {
  if (deaths === 0) return kills.toFixed(2);
  return (kills / deaths).toFixed(2);
};

export default function App() {
  const [searchQuery, setSearchQuery] = useState('');
  const [loading, setLoading] = useState(false);
  const [data, setData] = useState<AvalonBattlePerformance | null>(null);
  const [error, setError] = useState('');

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!searchQuery.trim()) return;

    setLoading(true);
    setError('');
    setData(null);

    try {
      const response = await fetch(`http://127.0.0.1:8080/api/v1/performance?player=${encodeURIComponent(searchQuery)}`);
      if (!response.ok) {
        throw new Error(`Error: ${response.status} ${response.statusText}`);
      }
      const result: AvalonBattlePerformance = await response.json();
      setData(result);
    } catch (err) {
      console.error(err);
      setError('Failed to fetch player data. Please ensure the local server is running.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-slate-950 text-slate-200 font-sans selection:bg-indigo-500/30">
      {/* Header & Search */}
      <header className="border-b border-slate-800 bg-slate-900/50 backdrop-blur-md sticky top-0 z-10">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4 flex flex-col sm:flex-row items-center justify-between gap-4">
          <div className="flex items-center gap-2">
            <Swords className="w-8 h-8 text-indigo-400" />
            <h1 className="text-xl font-bold tracking-tight text-white">Albion Battle Reports</h1>
          </div>
          
          <form onSubmit={handleSearch} className="w-full sm:w-auto relative">
            <div className="relative flex items-center">
              <Search className="absolute left-3 w-5 h-5 text-slate-400" />
              <input
                type="text"
                placeholder="Search player name..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="w-full sm:w-80 bg-slate-800/50 border border-slate-700 rounded-full py-2 pl-10 pr-4 text-sm text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                disabled={loading}
              />
              <button 
                type="submit" 
                disabled={loading || !searchQuery.trim()}
                className="absolute right-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-full px-3 py-1 text-xs font-medium transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Search
              </button>
            </div>
          </form>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {/* Loading State */}
        {loading && (
          <div className="flex flex-col items-center justify-center py-20">
            <Loader2 className="w-12 h-12 text-indigo-500 animate-spin mb-4" />
            <p className="text-slate-400 animate-pulse">Fetching battle records from Avalon...</p>
          </div>
        )}

        {/* Error State */}
        {error && !loading && (
          <div className="bg-red-500/10 border border-red-500/20 rounded-lg p-4 text-center text-red-400">
            {error}
          </div>
        )}

        {/* Empty State */}
        {!data && !loading && !error && (
          <div className="flex flex-col items-center justify-center py-32 text-center">
            <div className="w-20 h-20 bg-slate-800 rounded-full flex items-center justify-center mb-6">
              <Target className="w-10 h-10 text-slate-500" />
            </div>
            <h2 className="text-2xl font-semibold text-white mb-2">Search for a Player</h2>
            <p className="text-slate-400 max-w-md">
              Enter an Albion Online player name to view their recent Avalon battle performance, win rates, and weapon usage statistics.
            </p>
          </div>
        )}

        {/* Dashboard */}
        {data && !loading && (
          <div className="space-y-8 animate-in fade-in slide-in-from-bottom-4 duration-500">
            {/* Player Header */}
            <div className="flex items-center gap-4">
              <div className="w-16 h-16 bg-gradient-to-br from-indigo-500 to-purple-600 rounded-xl flex items-center justify-center text-2xl font-bold text-white shadow-lg shadow-indigo-500/20">
                {data.PlayerName.charAt(0).toUpperCase()}
              </div>
              <div>
                <h2 className="text-3xl font-bold text-white">{data.PlayerName}</h2>
                <p className="text-slate-400">{data.BattleCnt} Recent Battles</p>
              </div>
            </div>

            {/* Stats Grid */}
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
              <StatCard 
                title="Win Rate" 
                value={`${((data.WinCnt / data.BattleCnt) * 100).toFixed(1)}%`}
                subtext={`${data.WinCnt}W - ${data.LoseCnt}L`}
                icon={<TrendingUp className="w-5 h-5 text-emerald-400" />}
              />
              <StatCard 
                title="Personal K/D" 
                value={calcKD(data.Kills, data.Deaths)}
                subtext={`${data.Kills} Kills / ${data.Deaths} Deaths`}
                icon={<Target className="w-5 h-5 text-indigo-400" />}
              />
              <StatCard 
                title="Team K/D" 
                value={calcKD(data.TeamKills, data.TeamDeaths)}
                subtext={`${data.TeamKills} Kills / ${data.TeamDeaths} Deaths`}
                icon={<Users className="w-5 h-5 text-blue-400" />}
              />
              <StatCard 
                title="Avg Team IP" 
                value={Math.round(
                  data.BattleRecords.reduce((acc, r) => {
                    const teamAvg = r.TeamMembers.reduce((sum, m) => sum + m.AverageItemPower, 0) / (r.TeamMembers.length || 1);
                    return acc + teamAvg;
                  }, 0) / data.BattleRecords.length
                ).toString()}
                subtext="Across all recent battles"
                icon={<Shield className="w-5 h-5 text-amber-400" />}
              />
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
              {/* Weapon Usage Pie Chart */}
              <div className="lg:col-span-1 bg-slate-900 border border-slate-800 rounded-2xl p-6">
                <h3 className="text-lg font-semibold text-white mb-6">Weapon Usage & Win Rate</h3>
                <WeaponChart records={data.BattleRecords} />
              </div>

              {/* Battle History */}
              <div className="lg:col-span-2 space-y-4">
                <h3 className="text-lg font-semibold text-white mb-4">Recent Battles</h3>
                <div className="space-y-3">
                  {data.BattleRecords.map((record) => (
                    <BattleCard key={record.BattleID} record={record} />
                  ))}
                </div>
              </div>
            </div>
          </div>
        )}
      </main>
    </div>
  );
}

function StatCard({ title, value, subtext, icon, key }: { title: string, value: string, subtext: string, icon: React.ReactNode, key?: React.Key }) {
  return (
    <div className="bg-slate-900 border border-slate-800 rounded-2xl p-5 flex flex-col">
      <div className="flex items-center justify-between mb-2">
        <span className="text-sm font-medium text-slate-400">{title}</span>
        <div className="p-2 bg-slate-800/50 rounded-lg">{icon}</div>
      </div>
      <div className="text-3xl font-bold text-white mb-1">{value}</div>
      <div className="text-xs text-slate-500">{subtext}</div>
    </div>
  );
}

function WeaponChart({ records, key }: { records: PlayerBattleSummary[], key?: React.Key }) {
  // Aggregate weapon data
  const weaponStats: Record<string, { count: number, wins: number }> = {};
  
  records.forEach(r => {
    const weapon = r.Player.Equipment.MainHand?.Type || 'Unknown';
    if (!weaponStats[weapon]) {
      weaponStats[weapon] = { count: 0, wins: 0 };
    }
    weaponStats[weapon].count += 1;
    // Determine win by checking if deaths are lower than a threshold, or we can just infer from team KD
    // Actually, we don't have explicit win/loss per battle in the summary struct directly, 
    // but we can infer it. Let's assume a win if TeamKills > TeamDeaths for now, or we can just pass it if we add it.
    // Wait, the mock data generates win/loss implicitly. Let's infer win if TeamKills > TeamDeaths.
    const isWin = r.TeamKills > r.TeamDeaths;
    if (isWin) {
      weaponStats[weapon].wins += 1;
    }
  });

  const data = Object.entries(weaponStats).map(([weapon, stats]) => ({
    name: formatWeaponName(weapon),
    value: stats.count,
    winRate: ((stats.wins / stats.count) * 100).toFixed(0),
    rawWeapon: weapon
  })).sort((a, b) => b.value - a.value);

  const COLORS = ['#6366f1', '#8b5cf6', '#ec4899', '#f43f5e', '#f97316', '#eab308', '#22c55e', '#06b6d4'];

  const CustomTooltip = ({ active, payload }: any) => {
    if (active && payload && payload.length) {
      const data = payload[0].payload;
      return (
        <div className="bg-slate-800 border border-slate-700 p-3 rounded-lg shadow-xl">
          <p className="font-semibold text-white mb-1">{data.name}</p>
          <p className="text-sm text-slate-300">Used: <span className="text-white font-medium">{data.value} times</span></p>
          <p className="text-sm text-slate-300">Win Rate: <span className={cn("font-medium", Number(data.winRate) >= 50 ? "text-emerald-400" : "text-rose-400")}>{data.winRate}%</span></p>
        </div>
      );
    }
    return null;
  };

  if (data.length === 0) {
    return <div className="h-64 flex items-center justify-center text-slate-500">No weapon data available</div>;
  }

  return (
    <div className="h-72 w-full">
      <ResponsiveContainer width="100%" height="100%">
        <PieChart>
          <Pie
            data={data}
            cx="50%"
            cy="45%"
            innerRadius={60}
            outerRadius={80}
            paddingAngle={5}
            dataKey="value"
            stroke="none"
          >
            {data.map((entry, index) => (
              <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
            ))}
          </Pie>
          <Tooltip content={<CustomTooltip />} />
          <Legend 
            verticalAlign="bottom" 
            height={36}
            content={(props) => {
              const { payload } = props;
              return (
                <ul className="flex flex-wrap justify-center gap-x-4 gap-y-2 text-xs">
                  {payload?.map((entry, index) => (
                    <li key={`item-${index}`} className="flex items-center text-slate-300">
                      <span className="w-2 h-2 rounded-full mr-2" style={{ backgroundColor: entry.color }} />
                      {entry.value} ({(data[index] as any).winRate}%)
                    </li>
                  ))}
                </ul>
              );
            }}
          />
        </PieChart>
      </ResponsiveContainer>
    </div>
  );
}

function BattleCard({ record }: { record: PlayerBattleSummary; key?: React.Key }) {
  const isWin = record.TeamKills > record.TeamDeaths;
  const weaponName = formatWeaponName(record.Player.Equipment.MainHand?.Type);
  
  // Calculate average team IP including the player
  const allMembers = [...record.TeamMembers, record.Player];
  const avgTeamIP = allMembers.reduce((sum, m) => sum + m.AverageItemPower, 0) / (allMembers.length || 1);

  const timeAgo = (dateString: string) => {
    const date = new Date(dateString);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    const diffHours = Math.floor(diffMins / 60);
    const diffDays = Math.floor(diffHours / 24);

    if (diffDays > 0) return `${diffDays}d ago`;
    if (diffHours > 0) return `${diffHours}h ago`;
    return `${diffMins}m ago`;
  };

  return (
    <div className="bg-slate-900 border border-slate-800 hover:border-slate-700 transition-colors rounded-xl p-4 flex flex-col sm:flex-row gap-4 items-start sm:items-center">
      {/* Status indicator */}
      <div className={cn(
        "w-2 h-16 rounded-full shrink-0 hidden sm:block",
        isWin ? "bg-emerald-500" : "bg-rose-500"
      )} />
      
      <div className="flex-1 min-w-0 w-full">
        <div className="flex items-center gap-3 mb-2">
          <span className={cn(
            "px-2.5 py-0.5 rounded-full text-xs font-bold uppercase tracking-wider",
            isWin ? "bg-emerald-500/10 text-emerald-400" : "bg-rose-500/10 text-rose-400"
          )}>
            {isWin ? 'Victory' : 'Defeat'}
          </span>
          <span className="text-sm text-slate-500">{timeAgo(record.StartTime)}</span>
          <span className="text-sm text-slate-500 ml-auto">ID: {record.BattleID}</span>
        </div>
        
        <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
          <div>
            <div className="text-xs text-slate-500 mb-1">Weapon</div>
            <div className="text-sm font-medium text-slate-200 truncate" title={weaponName}>
              {weaponName}
            </div>
          </div>
          
          <div>
            <div className="text-xs text-slate-500 mb-1">Personal K/D</div>
            <div className="text-sm font-medium text-slate-200">
              <span className="text-emerald-400">{record.Kills}</span>
              <span className="text-slate-600 mx-1">/</span>
              <span className="text-rose-400">{record.Deaths}</span>
              <span className="text-slate-500 ml-2 text-xs">({calcKD(record.Kills, record.Deaths)})</span>
            </div>
          </div>

          <div>
            <div className="text-xs text-slate-500 mb-1">Team K/D</div>
            <div className="text-sm font-medium text-slate-200">
              <span className="text-emerald-400">{record.TeamKills}</span>
              <span className="text-slate-600 mx-1">/</span>
              <span className="text-rose-400">{record.TeamDeaths}</span>
            </div>
          </div>

          <div>
            <div className="text-xs text-slate-500 mb-1">Avg Team IP</div>
            <div className="text-sm font-medium text-amber-400">
              {Math.round(avgTeamIP)}
            </div>
          </div>
        </div>
      </div>

      {/* Teammates */}
      <div className="w-full sm:w-48 shrink-0 border-t sm:border-t-0 sm:border-l border-slate-800 pt-3 sm:pt-0 sm:pl-4">
        <div className="text-xs text-slate-500 mb-2 flex items-center gap-1">
          <Users className="w-3 h-3" /> Teammates
        </div>
        <div className="flex flex-wrap gap-1">
          {record.TeamMembers.slice(0, 4).map((member, i) => (
            <div 
              key={i} 
              className="px-2 py-1 bg-slate-800 rounded text-xs text-slate-300 truncate max-w-[80px]"
              title={member.Name}
            >
              {member.Name}
            </div>
          ))}
          {record.TeamMembers.length > 4 && (
            <div className="px-2 py-1 bg-slate-800 rounded text-xs text-slate-400">
              +{record.TeamMembers.length - 4}
            </div>
          )}
          {record.TeamMembers.length === 0 && (
            <div className="text-xs text-slate-600 italic">Solo</div>
          )}
        </div>
      </div>
    </div>
  );
}

