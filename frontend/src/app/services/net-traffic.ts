import { Injectable, signal, OnDestroy } from '@angular/core';
import { TrafficHistory } from '@/app/models/traffic';
import { environment } from '@/environments/environment';

const EMPTY_HISTORY: TrafficHistory = {
  inbound: [],
  outbound: [],
};

@Injectable({
  providedIn: 'root',
})
export class NetTrafficService implements OnDestroy {
  private ws: WebSocket | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;

  private _traffic = signal<TrafficHistory>(EMPTY_HISTORY);
  traffic = this._traffic.asReadonly();

  constructor() {
    this.connect();
  }

  private connect(): void {
    const url = `${environment.wsBase}/ws/traffic`;
    this.ws = new WebSocket(url);

    this.ws.onmessage = (event) => {
      try {
        const data: TrafficHistory = JSON.parse(event.data);

        this._traffic.set(data);
      } catch (e) {
        console.error('[NetTrafficService] parse error', e);
      }
    };

    this.ws.onclose = () => {
      console.warn('[NetTrafficService] disconnected — retrying in 5s');
      this.reconnectTimer = setTimeout(() => this.connect(), 5000);
    };

    this.ws.onerror = (err) => {
      console.error('[NetTrafficService] ws error', err);
      this.ws?.close();
    };
  }

  ngOnDestroy(): void {
    if (this.reconnectTimer) clearTimeout(this.reconnectTimer);
    this.ws?.close();
  }
}
