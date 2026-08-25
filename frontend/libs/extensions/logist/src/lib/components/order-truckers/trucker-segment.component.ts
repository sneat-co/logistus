import {
  Component,
  OnChanges,
  SimpleChanges,
  inject,
  input
} from '@angular/core';
import {
  IonButton,
  IonButtons,
  IonCard,
  IonIcon,
  IonInput,
  IonItem,
  IonLabel,
} from '@ionic/angular';
import { ErrorLogger, IErrorLogger } from '@sneat/core';
import {
  IDeleteSegmentsRequest,
  ILogistOrderContext,
  IOrderCounterparty,
  IOrderSegment,
} from '../../dto';
import {
  IOrderPrintedDocContext,
  OrderPrintService,
} from '../../prints/order-print.service';
import { LogistOrderService } from '../../services';
import { SegmentContainerComponent } from './segment-container.component';

@Component({
  selector: 'sneat-trucker-segment',
  templateUrl: './trucker-segment.component.html',
  imports: [
    SegmentContainerComponent,
    IonItem,
    IonCard,
    IonLabel,
    IonInput,
    IonButtons,
    IonButton,
    IonIcon,
  ],
})
export class TruckerSegmentComponent implements OnChanges {
  private readonly orderService = inject(LogistOrderService);
  private readonly orderPrintService = inject(OrderPrintService);
  private readonly errorLogger = inject<IErrorLogger>(ErrorLogger);

  readonly order = input<ILogistOrderContext>();
  readonly orderSegment = input<IOrderSegment>();
  readonly trucker = input<IOrderCounterparty>();

  from?: IOrderCounterparty;
  to?: IOrderCounterparty;

  deleting = false;

  assignSegmentsToTransporter(): void {
    alert('not implemented yet');
  }

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['order'] || changes['segment']) {
      const order = this.order();
      this.from = order?.dbo?.counterparties?.find(
        (c) => {
        const orderSegment = this.orderSegment();
        return c.contactID === orderSegment?.from?.contactID &&
          c.role == orderSegment?.from?.role;
      },
      );
      this.to = order?.dbo?.counterparties?.find(
        (c) => {
        const orderSegment = this.orderSegment();
        return c.contactID === orderSegment?.to?.contactID &&
          c.role == orderSegment?.to?.role;
      },
      );
    }
  }

  print(event: Event): void {
    const order = this.order();
    if (!order) {
      return;
    }
    const ctx: IOrderPrintedDocContext = {
      ...order,
    };
    this.orderPrintService.openOrderPrintedDocument(
      event,
      'trucker-summary',
      ctx,
    );
  }

  deleteTruckerSegments(): void {
    const order = this.order();
    if (!order) {
      throw new Error('order is required');
    }
    const orderSegment = this.orderSegment();
    if (!orderSegment) {
      throw new Error('orderSegment is required');
    }
    const request: IDeleteSegmentsRequest = {
      orderID: order.id,
      spaceID: order.space.id,
      fromShippingPointID: orderSegment.from.shippingPointID,
      toShippingPointID: orderSegment.to.shippingPointID,
      byContactID: orderSegment.byContactID,
    };

    this.deleting = true;
    this.orderService.deleteSegments(request).subscribe({
      // eslint-disable-next-line @typescript-eslint/no-empty-function
      next: () => {},
      error: (err) => {
        this.deleting = false;
        this.errorLogger.logError(err, 'Failed to delete trucker segments');
      },
    });
  }
}
