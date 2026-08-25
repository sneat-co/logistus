import {
  Component,
  EventEmitter,
  OnChanges,
  Output,
  SimpleChanges,
  input
} from '@angular/core';
import { IonCard, IonItemDivider } from '@ionic/angular';
import { ILogistOrderContext, IOrderCounterparty } from '../../dto';
import { DispatcherComponent } from './dispatcher.component';

@Component({
  selector: 'sneat-dispatchers',
  templateUrl: './dispatchers.component.html',
  imports: [IonItemDivider, DispatcherComponent, IonCard],
})
export class DispatchersComponent implements OnChanges {
  readonly order = input<ILogistOrderContext>();
  @Output() readonly orderChange = new EventEmitter<ILogistOrderContext>();

  protected dispatchers?: readonly IOrderCounterparty[];

  protected readonly counterpartyKey = (i: number, c: IOrderCounterparty) =>
    `${c.contactID}&${c.role}`;

  ngOnChanges(_changes: SimpleChanges): void {
    const order = this.order();
    if (order?.dbo) {
      this.dispatchers =
        order.dbo.counterparties?.filter((c) => c.role === 'dispatcher') ||
        [];
    } else {
      this.dispatchers = undefined;
    }
    console.log(
      'DispatchersComponent.ngOnChanges',
      order,
      this.dispatchers,
    );
  }
}
