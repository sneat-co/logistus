import {
  Component,
  OnChanges,
  SimpleChanges,
  inject,
  input
} from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule } from '@angular/forms';
import {
  IonButton,
  IonButtons,
  IonIcon,
  IonInput,
  IonItem,
  IonLabel,
} from '@ionic/angular';
import { excludeUndefined } from '@sneat/core';
import { ErrorLogger, IErrorLogger } from '@sneat/core';
import {
  IContainerPoint,
  IContainerSegment,
  IDeleteSegmentsRequest,
  ILogistOrderContext,
  IOrderContainer,
} from '../../dto';
import { LogistOrderService } from '../../services';
import { FreightLoadForm } from '../freight-load-form/freight-load-form.component';

@Component({
  selector: 'sneat-segment-container',
  templateUrl: './segment-container.component.html',
  imports: [
    IonItem,
    IonLabel,
    IonInput,
    IonButtons,
    IonButton,
    ReactiveFormsModule,
    IonIcon,
  ],
})
export class SegmentContainerComponent implements OnChanges {
  private readonly errorLogger = inject<IErrorLogger>(ErrorLogger);
  private readonly orderService = inject(LogistOrderService);

  readonly order = input<ILogistOrderContext>();
  readonly segment = input<IContainerSegment>();

  readonly freightLoadForm = new FreightLoadForm();

  container?: IOrderContainer;
  from?: IContainerPoint;

  deleting = false;

  departureDate = new FormControl<string>('');
  arrivalDate = new FormControl<string>('');

  form = new FormGroup({
    departureDate: this.departureDate,
    arrivalDate: this.arrivalDate,
  });

  constructor() {
    this.form.disable();
  }

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['containerID'] || changes['order']) {
      const segment = this.segment();
      const containerID = segment?.containerID;
      const order = this.order();
      this.container = order?.dbo?.containers?.find(
        (c) => c.id === containerID,
      );

      const fromShippingPointID = segment?.from?.shippingPointID;
      this.from = order?.dbo?.containerPoints?.find(
        (p) =>
          p.containerID === containerID &&
          p.shippingPointID === fromShippingPointID,
      );
    }
    if (changes['segment']) {
      this.setDates();
    }
  }

  private setDates(): void {
    const segment = this.segment();
    if (segment) {
      this.departureDate.setValue(segment.dates?.start || '');
      this.arrivalDate.setValue(segment.dates?.end || '');
      if (!this.form.enabled) {
        this.form.enable();
      }
    } else {
      this.form.disable();
    }
  }

  delete(): void {
    const order = this.order();
    if (!order?.id) {
      return;
    }
    const segment = this.segment();
    const containerID = segment?.containerID;
    if (!containerID) {
      return;
    }
    this.deleting = true;
    const request: IDeleteSegmentsRequest =
      excludeUndefined<IDeleteSegmentsRequest>({
        spaceID: order.space.id,
        orderID: order.id,
        containerIDs: [containerID],
        fromShippingPointID: segment?.from.shippingPointID,
        toShippingPointID: segment?.to.shippingPointID,
        byContactID: segment?.byContactID,
      });
    this.orderService.deleteSegments(request).subscribe({
      error: (err) => {
        this.deleting = false;
        this.errorLogger.logError(err, 'Failed to delete container segment');
      },
    });
  }

  notImplemented(): void {
    alert('Not implemented yet');
  }

  resetChanges(): void {
    this.form.reset();
    this.setDates();
  }

  saveChanges(): void {
    this.freightLoadForm.group.reset();
  }
}
