import { ChangeDetectionStrategy, Component } from '@angular/core';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-organization-page',
  templateUrl: './organization-page.component.html',
})
export class OrganizationPageComponent {}
