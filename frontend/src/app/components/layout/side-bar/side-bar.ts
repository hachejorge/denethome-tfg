import { Component } from '@angular/core';
import { SideBarHeader } from './side-bar-header/side-bar-header';
import { SideBarMenu } from './side-bar-menu/side-bar-menu';

@Component({
  selector: 'app-side-bar',
  imports: [SideBarHeader, SideBarMenu],
  template: `
    <div class="flex flex-col gap-4">
      <app-side-bar-header />
      <app-side-bar-menu />
    </div>
  `,
})
export class SideBar {}
