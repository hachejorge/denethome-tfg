import { Chart } from 'chart.js';

export function registerChartDefaults(): void {
  Chart.defaults.font.family = "'Amaranth', sans-serif";
  Chart.defaults.font.size = 13;
  Chart.defaults.color = 'white';
}
