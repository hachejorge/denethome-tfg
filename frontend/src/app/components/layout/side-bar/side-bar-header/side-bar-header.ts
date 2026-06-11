import { ChangeDetectionStrategy, Component } from '@angular/core';

@Component({
  selector: 'app-side-bar-header',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="glass-card w-full">
      <img src="assets/images/full_logo.png" alt="Logo" class="w-35 overflow-hidden" />
    </div>
  `,
})
export class SideBarHeader {}
