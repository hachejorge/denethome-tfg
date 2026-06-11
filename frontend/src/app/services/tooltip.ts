import { Injectable, signal } from '@angular/core';

export interface TooltipState {
  visible: boolean;
  text: string;
  top: number;
  left: number;
}

@Injectable({ providedIn: 'root' })
export class TooltipService {
  state = signal<TooltipState>({ visible: false, text: '', top: 0, left: 0 });

  show(text: string, top: number, left: number) {
    this.state.set({ visible: true, text, top, left });
  }

  hide() {
    this.state.set({ ...this.state(), visible: false });
  }
}
