import {
  ChangeDetectorRef,
  Component,
  OnChanges,
  SimpleChanges,
  inject,
  input,
  model,
} from '@angular/core';
import {
  FormControl,
  FormGroup,
  FormsModule,
  ReactiveFormsModule,
} from '@angular/forms';
import { RouterLink } from '@angular/router';
import {
  IonButton,
  IonButtons,
  IonCol,
  IonGrid,
  IonIcon,
  IonInput,
  IonItem,
  IonItemDivider,
  IonItemGroup,
  IonLabel,
  IonRow,
  IonSegment,
  IonSegmentButton,
  IonTextarea,
} from '@ionic/angular';
import { ErrorLogger, IErrorLogger } from '@sneat/core';
import { ISpaceContext } from '@sneat/space-models';
import {
  IContainerPoint,
  IContainerRequest,
  IContainerSegment,
  IFreightLoad,
  ILogistOrderContext,
  IOrderContainer,
  ISetContainerFieldsRequest,
} from '../../dto';
import { LogistOrderService } from '../../services';
import { NewSegmentService } from '../new-segment/new-segment.service';
import {
  INewShippingPointParams,
  NewShippingPointService,
} from '../new-shipping-point/new-shipping-point.service';
import { ShippingPointsSelectorService } from '../shipping-points-selector/shipping-points-selector.service';
import { ContainerSegmentsComponent } from './container-segments.component';
import { OrderContainerPointComponent } from './order-container-point.component';

@Component({
  selector: 'sneat-order-container',
  templateUrl: './order-container.component.html',
  imports: [
    ContainerSegmentsComponent,
    IonItemGroup,
    IonLabel,
    IonButtons,
    IonButton,
    RouterLink,
    IonItemDivider,
    IonIcon,
    IonGrid,
    IonRow,
    IonCol,
    IonItem,
    IonInput,
    ReactiveFormsModule,
    IonSegmentButton,
    IonSegment,
    OrderContainerPointComponent,
    FormsModule,
    IonTextarea,
  ],
})
export class OrderContainerComponent implements OnChanges {
  private readonly errorLogger = inject<IErrorLogger>(ErrorLogger);
  private readonly changeDetector = inject(ChangeDetectorRef);
  private readonly orderService = inject(LogistOrderService);
  private readonly newSegmentService = inject(NewSegmentService);
  private readonly shippingPointsSelectorService = inject(
    ShippingPointsSelectorService,
  );
  private readonly newShippingPointService = inject(NewShippingPointService);

  readonly container = model<IOrderContainer>();
  readonly order = input<ILogistOrderContext>();
  readonly space = input.required<ISpaceContext | undefined>();
  readonly i = input<number>();

  protected tab: 'points' | 'route' | 'notes' = 'points';

  protected containerSegments?: IContainerSegment[];
  protected containerPoints?: IContainerPoint[];

  protected deleting = false;
  protected saving = false;

  protected readonly number = new FormControl<string>('');
  protected readonly instructions = new FormControl<string>('');

  protected readonly containerFormGroup = new FormGroup({
    number: this.number,
    instructions: this.instructions,
  });

  protected containerPointKey(containerPoint: IContainerPoint): string {
    return `${containerPoint.containerID}-${containerPoint.shippingPointID}`;
  }

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['container']) {
      this.setFormValues();
    }
    if (changes['order'] || changes['container']) {
      const container = this.container();
      const containerID = container?.id;
      this.containerSegments = containerID
        ? this.order()?.dbo?.segments?.filter(
            (s) => s.containerID === containerID,
          )
        : undefined;
      console.log(
        'containerID',
        containerID,
        'containerSegments',
        this.containerSegments,
      );
      this.containerPoints = containerID
        ? this.order()?.dbo?.containerPoints?.filter(
            (cp) => cp.containerID === containerID,
          )
        : undefined;
      if (containerID) {
        if (!this.containerPoints) {
          this.containerPoints = [];
        }
        if (!this.containerSegments) {
          this.containerSegments = [];
        }
      }
      if (this.containerPoints?.length && container) {
        this.container.set({
          ...container,
          ...this.containerPoints.reduce(
            (total, cp) => ({
              totalLoad: {
                numberOfPallets:
                  (total.totalLoad.numberOfPallets || 0) +
                  (cp.toLoad?.numberOfPallets || 0),
                grossWeightKg:
                  (total.totalLoad.grossWeightKg || 0) +
                  (cp.toLoad?.grossWeightKg || 0),
                volumeM3:
                  (total.totalLoad.volumeM3 || 0) + (cp.toLoad?.volumeM3 || 0),
              },
              totalUnload: {
                numberOfPallets:
                  (total.totalUnload.numberOfPallets || 0) +
                  (cp.toUnload?.numberOfPallets || 0),
                grossWeightKg:
                  (total.totalUnload.grossWeightKg || 0) +
                  (cp.toUnload?.grossWeightKg || 0),
                volumeM3:
                  (total.totalUnload.volumeM3 || 0) +
                  (cp.toUnload?.volumeM3 || 0),
              },
            }),
            { totalLoad: {} as IFreightLoad, totalUnload: {} as IFreightLoad },
          ),
        });
      }
    }
  }

  setFormValues(): void {
    const container = this.container();
    this.number.setValue(container?.number || '');
    this.instructions.setValue(container?.instructions || '');
  }

  cancelEditing(event: Event): void {
    event.stopPropagation();
    event.preventDefault();
    this.setFormValues();
    this.containerFormGroup.markAsPristine();
    // setTimeout(() => {
    // 	this.containerFormGroup.markAsPristine();
    // }, 100);
  }

  print(event: Event): boolean {
    event.stopPropagation();
    event.preventDefault();
    return false;
  }

  save(event: Event): void {
    event.stopPropagation();
    event.preventDefault();
    this.saving = true;
    this.containerFormGroup.markAsPending();
    const spaceID = this.space()?.id,
      orderID = this.order()?.id,
      containerID = this.container()?.id;
    if (!spaceID || !orderID || !containerID) {
      return;
    }
    const request: ISetContainerFieldsRequest = {
      spaceID: spaceID,
      orderID,
      containerID,
      setStrings: {},
    };
    if (this.number.dirty) {
      request.setStrings['number'] = this.number.value || '';
    }
    if (this.instructions.dirty) {
      request.setStrings['instructions'] = this.instructions.value || '';
    }

    this.orderService.setContainerFields(request).subscribe({
      next: () => {
        this.saving = false;
        this.containerFormGroup.markAsPristine();
        this.changeDetector.detectChanges();
      },
      error: (err) => {
        this.saving = false;
        this.errorLogger.logError(
          err,
          'Failed to save changes to container record.',
        );
      },
    });
  }

  delete(event: Event): void {
    event.stopPropagation();
    event.preventDefault();
    const container = this.container();
    if (!container) {
      this.errorLogger.logError(
        'ContainerFormComponent.delete(): container is undefined',
      );
      return;
    }
    const order = this.order();
    if (!order) {
      this.errorLogger.logError(
        'ContainerFormComponent.delete(): order is undefined',
      );
      return;
    }
    const space = this.space();
    if (!space) {
      this.errorLogger.logError(
        'ContainerFormComponent.delete(): team is undefined',
      );
      return;
    }
    const request: IContainerRequest = {
      spaceID: space.id,
      orderID: order.id,
      containerID: container.id,
    };
    this.deleting = true;
    this.orderService.deleteContainer(request).subscribe({
      next: () => {
        this.deleting = false;
      },
      error: (err) => {
        this.errorLogger.logError(err, 'Failed to delete container');
        this.deleting = false;
      },
    });
  }

  addPoints(event: Event): void {
    event.stopPropagation();
    event.preventDefault();
    const order = this.order();
    const container = this.container();
    if (!order || !container) {
      return;
    }
    if (order.dbo?.shippingPoints?.length) {
      this.shippingPointsSelectorService
        .selectShippingPointsInModal(order, container)
        .then((points) => console.log('points', points))
        .catch(
          this.errorLogger.logErrorHandler('Failed to select shipping points'),
        );
    } else {
      const props: INewShippingPointParams = {
        order: order,
        container: this.container(),
      };
      this.newShippingPointService
        .openNewShippingPointDialog(props)
        .then((/*modal*/) => {
          // this.modal = modal;
          // modal.onDidDismiss().then(() => {
          // 	this.modal = undefined;
          // });
        })
        .catch(
          this.errorLogger.logErrorHandler(
            'Failed to open new shipping point form',
          ),
        );
    }
  }

  async addSegment(event: Event): Promise<void> {
    event.stopPropagation();
    event.preventDefault();
    const order = this.order();
    if (!order) {
      return;
    }
    await this.newSegmentService.openNewSegmentDialog({
      order: order,
      container: this.container(),
    });
  }
}
