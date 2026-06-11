import { Component, Input } from '@angular/core';
import { ThreatIntel } from '@/app/models/threat';
import { CommonModule } from '@angular/common';
import { TranslateModule } from '@ngx-translate/core';
import { FlagComponent } from '../../shared/flag/flag';

@Component({
  selector: 'app-threat-item',
  standalone: true,
  imports: [CommonModule, TranslateModule, FlagComponent],
  template: `
    <div class="over-glass-class flex items-stretch gap-3 p-3">
      <!-- BLOQUE 1: Info general -->
      <div class="flex-1 flex flex-col justify-center gap- min-w-0">
        <div class="flex flex-col">
          <span class="text-sm">{{ 'THREATS.ITEM.IP' | translate }}</span>
          <span class="font-bold text-lg tracking-wide">{{ threat.ip }}</span>
        </div>
        <span class="text-semibold text-md px-1 rounded-lg w-fit" [style.background]="riskColor">
          {{ threat.riskScore }}% {{ riskLabel | translate }}
        </span>
        <div class="flex flex-col text-sm gap-0.5">
          <span class="flex items-center gap-1 truncate">
            <i class="fa-solid fa-globe w-3.5 text-center shrink-0"></i>
            <span class="truncate">{{
              threat.domain || ('THREATS.ITEM.UNKNOWN_DOMAIN' | translate)
            }}</span>
          </span>
          @if (threat.country) {
            <span class="flex items-center gap-1 truncate">
              <span class="ml-0.5 w-3.5 flex items-center justify-center shrink-0">
                <app-flag [countryCode]="threat.country" [size]="14"></app-flag>
              </span>
              <span class="truncate">{{
                threat.country || ('THREATS.ITEM.UNKNOWN_COUNTRY' | translate)
              }}</span>
            </span>
          }
        </div>
      </div>

      <!-- SEPARADOR -->
      <div class="w-px bg-white/60 self-stretch hidden sm:block shrink-0"></div>

      <!-- BLOQUE 2: AbuseIPDB -->
      <div class="flex-1 over-glass-class rounded-lg p-3 flex flex-col gap-2 min-w-0">
        <span class="text-xs font-bold uppercase tracking-widest">AbuseIPDB</span>
        <div class="flex flex-col gap-1">
          <div class="flex justify-between text-xs">
            <span>{{ 'THREATS.ITEM.ABUSE_SCORE' | translate }}</span>
            <span class="font-bold">{{ threat.abuseScore ?? '—' }}</span>
          </div>
          <div class="h-1.5 rounded-full bg-white/10 overflow-hidden">
            <div
              class="h-full rounded-full transition-all duration-500"
              [style.width]="(threat.abuseScore ?? 0) + '%'"
              [style.background]="getScoreColor(threat.abuseScore)"
            ></div>
          </div>
        </div>
        <div class="text-xs">
          <i class="fa-solid fa-flag mr-1"></i>
          {{ 'THREATS.ITEM.REPORTS' | translate }}:
          <span class="font-semibold">{{ threat.totalReports ?? '—' }}</span>
        </div>
      </div>

      <!-- BLOQUE 3: VirusTotal -->
      <div class="hidden md:flex flex-col flex-1 over-glass-class rounded-lg p-3 gap-2 min-w-0">
        <span class="text-xs font-bold uppercase tracking-widest">VirusTotal</span>
        <div class="flex flex-col gap-1 text-xs">
          <div class="flex justify-between">
            <span>{{ 'THREATS.ITEM.REPUTATION' | translate }}</span>
            <span class="font-bold">
              {{ threat.reputation ?? '—' }}
            </span>
          </div>
          <div class="grid grid-cols-2 gap-x-3 gap-y-0.5 mt-1">
            <div class="flex justify-between">
              <span>
                <i class="fa-solid fa-circle-xmark mr-1 text-xs" style="color: #1B1B1E"></i>
                {{ 'THREATS.ITEM.MALICIOUS' | translate }}
              </span>
              <span class="font-semibold">{{ threat.malicious ?? '—' }}</span>
            </div>
            <div class="flex justify-between">
              <span>
                <i class="fa-solid fa-triangle-exclamation mr-1 text-xs" style="color: #373F51"></i>
                {{ 'THREATS.ITEM.SUSPICIOUS' | translate }}
              </span>
              <span class="font-semibold">{{ threat.suspicious ?? '—' }}</span>
            </div>
            <div class="flex justify-between">
              <span>
                <i class="fa-solid fa-circle-check mr-1 text-xs" style="color: #A9BCD0"></i>
                {{ 'THREATS.ITEM.HARMLESS' | translate }}
              </span>
              <span class="font-semibold">{{ threat.harmless ?? '—' }}</span>
            </div>
            <div class="flex justify-between">
              <span>
                <i class="fa-solid fa-circle-question mr-1 text-xs"></i>
                {{ 'THREATS.ITEM.UNDETECTED' | translate }}
              </span>
              <span class="font-semibold">{{ threat.undetected ?? '—' }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- BLOQUE 4: Neutrino -->
      <div class="hidden lg:flex flex-col flex-1 over-glass-class rounded-lg p-3 gap-2 min-w-0">
        <span class="text-xs font-bold uppercase tracking-widest">Neutrino</span>

        @if (topNeutrinoFlag) {
          <div
            class="flex items-center gap-2 rounded-md px-2 py-1.5"
            [style.background]="topNeutrinoFlag.color"
          >
            <i class="fa-solid {{ topNeutrinoFlag.icon }} text-sm"></i>
            <span class="text-xs font-semibold">
              {{ topNeutrinoFlag.label | translate }}
            </span>
          </div>
        } @else {
          <span class="text-xs italic">{{ 'THREATS.ITEM.NO_FLAGS' | translate }}</span>
        }

        <div class="flex flex-wrap gap-1 mt-auto">
          @for (flag of secondaryFlags; track flag.key) {
            <span
              class="text-xs px-1.5 py-0.5 rounded flex items-center gap-1"
              [style.background]="flag.color"
            >
              <i class="fa-solid {{ flag.icon }} text-xs"></i>
              {{ flag.label | translate }}
            </span>
          }
        </div>
      </div>
    </div>
  `,
})
export class ThreatItem {
  @Input() threat!: ThreatIntel;

  // Devuelve el color según rango de 20 en 20
  get riskColor(): string {
    return this.getScoreColor(this.threat.riskScore);
  }

  getScoreColor(score: number | undefined): string {
    if (score === undefined) return '#373F51';
    if (score <= 20) return '#A9BCD0'; // level 1 — bajo
    if (score <= 40) return '#58A4B0'; // level 2 — moderado
    if (score <= 60) return '#081047'; // level 3 — medio
    if (score <= 80) return '#373F51'; // level 4 — alto
    return '#1B1B1E'; // level 5 — crítico
  }
  get riskLabel(): string {
    const s = this.threat.riskScore;
    if (s <= 20) return 'THREATS.RISK.LOW';
    if (s <= 40) return 'THREATS.RISK.SUSPICIOUS';
    if (s <= 60) return 'THREATS.RISK.MEDIUM';
    if (s <= 80) return 'THREATS.RISK.HIGH';
    return 'THREATS.RISK.CRITICAL';
  }

  private readonly neutrinoFlags = [
    {
      key: 'isMalware',
      label: 'THREATS.NEUTRINO.MALWARE',
      icon: 'fa-skull-crossbones',
      color: '#1B1B1E',
    }, // crítico
    {
      key: 'isExploitBot',
      label: 'THREATS.NEUTRINO.EXPLOIT_BOT',
      icon: 'fa-bug',
      color: '#373F51',
    }, // alto
    {
      key: 'isHijacked',
      label: 'THREATS.NEUTRINO.HIJACKED',
      icon: 'fa-user-secret',
      color: '#373F51',
    }, // alto
    { key: 'isSpyware', label: 'THREATS.NEUTRINO.SPYWARE', icon: 'fa-eye', color: '#081047' }, // medio
    { key: 'isTor', label: 'THREATS.NEUTRINO.TOR', icon: 'fa-circle-nodes', color: '#081047' }, // medio
    { key: 'isBot', label: 'THREATS.NEUTRINO.BOT', icon: 'fa-robot', color: '#58A4B0' }, // sospechoso
    { key: 'isProxy', label: 'THREATS.NEUTRINO.PROXY', icon: 'fa-server', color: '#58A4B0' }, // sospechoso
    { key: 'isVpn', label: 'THREATS.NEUTRINO.VPN', icon: 'fa-shield', color: '#A9BCD0' }, // bajo
    { key: 'isSpamBot', label: 'THREATS.NEUTRINO.SPAM_BOT', icon: 'fa-envelope', color: '#A9BCD0' }, // bajo
  ];

  get activeFlags() {
    return this.neutrinoFlags.filter((f) => (this.threat as any)[f.key] === true);
  }

  get topNeutrinoFlag() {
    return this.activeFlags[0] ?? null;
  }

  get secondaryFlags() {
    return this.activeFlags.slice(1);
  }
}
