import { Component, input } from '@angular/core';
import { IonCard, IonItemDivider, IonLabel } from '@ionic/angular';
import { ISpaceContext } from '@sneat/space-models';
import { ILogistOrderContext } from '../../dto';

@Component({
  selector: 'sneat-order-segments',
  templateUrl: './order-segments.component.html',
  imports: [IonCard, IonItemDivider, IonLabel],
})
export class OrderSegmentsComponent {
  readonly space = input.required<ISpaceContext | undefined>();
  readonly order = input<ILogistOrderContext>();
}
