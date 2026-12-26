export type Distribution = {
  value: string;
  devices: number;
  launches: number;
};

type VersionDistribution = {
  version: string;
  versionCode: string;
  devices: number;
  launches: number;
};

export type TrendPoint = {
  date: string;
  launches: number;
  activeDevices: number;
  newDevices: number;
};

export type PublicMetrics = {
  generatedAt: string;
  days: number;
  overview: {
    generatedAt: string;
    totalDevices: number;
    totalLaunches: number;
    activeToday: number;
    activeThisWeek: number;
    newToday: number;
  };
  trend: TrendPoint[];
  distributions: {
    versions: VersionDistribution[];
    androidVersion: Distribution[];
    manufacturer: Distribution[];
  };
};
