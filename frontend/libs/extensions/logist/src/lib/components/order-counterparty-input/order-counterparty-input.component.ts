import {
  Component,
  EventEmitter,
  OnChanges,
  Output,
  SimpleChanges,
  inject,
  input,
  model,
} from '@angular/core';
import {
  IContactContext,
  LogistOrderContactRole,
  ContactType,
} from '@sneat/extension-contactus-contract';
import { ContactInputComponent } from '@sneat/extension-contactus-ui';
import { LogistOrderService } from '../../services';
import { ErrorLogger, IErrorLogger } from '@sneat/core';
import { ISpaceContext } from '@sneat/space-models';
import {
  CounterpartyRole,
  IDeleteCounterpartyRequest,
  ILogistOrderContext,
  IOrderCounterparty,
  IOrderCounterpartyRef,
  ISetOrderCounterpartiesRequest,
} from '../../dto';

@Component({
  selector: 'sneat-logist-order-counterparty-input',
  templateUrl: './order-counterparty-input.component.html',
  imports: [ContactInputComponent],
})
export class OrderCounterpartyInputComponent implements OnChanges {
  private readonly errorLogger = inject<IErrorLogger>(ErrorLogger);
  private readonly orderService = inject(LogistOrderService);

  readonly label = input<string>();
  readonly canReset = input(false);
  readonly labelPosition = input<'fixed' | 'stacked' | 'floating'>();
  readonly readonly = input(false);
  readonly space = input.required<ISpaceContext | undefined>();

  readonly counterpartyRole = input<CounterpartyRole>();

  readonly contactRole = input<LogistOrderContactRole>();
  readonly contactType = input<ContactType>();

  readonly parentType = input<ContactType>('company');
  readonly parentRole = input<LogistOrderContactRole>();

  readonly canChangeContact = input(true);
  readonly contactID = input<string>();

  readonly selectOnly = input(false);

  readonly order = model<ILogistOrderContext>();

  @Output() counterpartyChange = new EventEmitter<IOrderCounterpartyRef>();

  protected contact?: IContactContext;
  protected parentContact?: IContactContext;

  protected deleting = false;

  ngOnChanges(changes: SimpleChanges): void {
    // console.log('OrderCounterpartyInputComponent.ngOnChanges()', changes);
    if (
      changes['order'] ||
      changes['contactID'] ||
      changes['counterpartyRole'] ||
      changes['contactRole'] ||
      changes['parentRole']
    ) {
      this.setContacts();
    }
  }

  private setContacts(): void {
    const order = this.order();
    if (!order) {
      return;
    }
    const space = this.space();
    if (!space) {
      throw new Error('Space is not set');
    }
    const contactFromCounterparty = (
      counterparty: IOrderCounterparty,
    ): IContactContext => ({
      space,
      id: counterparty.contactID,
      brief: {
        type: 'company',
        countryID: counterparty.countryID,
        title: counterparty.title,
        names: { fullName: counterparty.title },
      },
    });
    this.contact = undefined;
    const counterparties = this.contactID()
      ? order?.dbo?.counterparties?.filter(
          (c) =>
            c.contactID === this.contactID() && c.role === this.counterpartyRole(),
        )
      : order?.dbo?.counterparties?.filter(
          (c) => c.role === this.counterpartyRole(),
        );
    if (counterparties && counterparties.length === 1) {
      const counterparty = counterparties[0];
      this.contact = contactFromCounterparty(counterparty);
      if (counterparty.parent) {
        const parentCounterparty = order?.dbo?.counterparties?.find(
          (c) => c.contactID === counterparty.parent?.contactID,
        );
        if (parentCounterparty) {
          this.parentContact = contactFromCounterparty(parentCounterparty);
        }
      }
    }
  }

  protected onContactChanged(contact?: IContactContext): void {
    if (this.selectOnly()) {
      return;
    }
    const space = this.space();
    if (!space) {
      console.error('onContactChanged(): !this.team');
      return;
    }
    const counterpartyRole = this.counterpartyRole();
    if (!counterpartyRole) {
      console.error('onContactChanged(): !this.counterpartyRole');
      return;
    }
    let order = this.order();
    if (!order) {
      return;
    }
    let orderDto = order?.dbo;

    if (!orderDto) {
      console.error('onContactChanged(): !this.order.dto');
      return;
    }

    if (!contact) {
      if (!this.contact) {
        return;
      }
      console.error('Not implemented counterparty removal');
      const request: IDeleteCounterpartyRequest = {
        orderID: order.id,
        spaceID: space.id,
        contactID: this.contact.id,
        role: counterpartyRole,
      };
      this.deleting = true;
      this.orderService.deleteCounterparty(request).subscribe({
        next: () => {
          this.contact = undefined;
          this.deleting = false;
        },
        error: (err) => {
          this.deleting = false;
          this.errorLogger.logError(
            err,
            `Failed to remove counterparty with role=${this.counterpartyRole()} from the order`,
          );
        },
      });
      return;
    }

    const orderValue = this.order();
    if (!orderValue?.id) {
      const newCounterparty: IOrderCounterparty = {
        contactID: contact.id,
        role: counterpartyRole,
        title: contact?.brief?.title || contact.id,
        countryID: contact?.brief?.countryID || '--',
      };
      const i =
        orderDto.counterparties?.findIndex(
          (c) => c.role === this.contactRole(),
        ) ?? -1;
      if (i >= 0) {
        if (orderDto.counterparties) {
          orderDto = {
            ...orderDto,
            counterparties: [
              ...orderDto.counterparties.slice(0, i),
              newCounterparty,
              ...orderDto.counterparties.slice(i + 1),
            ],
          };
        }
      } else {
        if (orderDto) {
          orderDto = {
            ...orderDto,
            counterparties: orderDto.counterparties
              ? [...orderDto.counterparties, newCounterparty]
              : [newCounterparty],
          };
        }
      }
      if (!orderDto.route) {
        orderDto = { ...orderDto, route: {} };
      }
      switch (this.contactRole()) {
        case 'consignee':
        case 'notify_party':
          if (orderDto.route) {
            orderDto = {
              ...orderDto,
              route: {
                ...orderDto.route,
                destination: {
                  countryID: newCounterparty.countryID,
                },
              },
            };
          }
          break;
        case 'freight_agent':
        case 'shipper':
          if (orderDto.route) {
            orderDto = {
              ...orderDto,
              route: {
                ...orderDto.route,
                origin: {
                  countryID: newCounterparty.countryID,
                },
              },
            };
          }
          break;
      }
      if (order) {
        order = { ...order, dbo: orderDto };
      }
      this.emitOrder(order);
      this.counterpartyChange.emit(newCounterparty);
      return;
    }
    let request: ISetOrderCounterpartiesRequest = {
      spaceID: space.id,
      orderID: orderValue.id,
      counterparties: [
        {
          contactID: contact.id.substring(contact.id.indexOf(':') + 1),
          role: counterpartyRole,
        },
      ],
    };
    const parentRole = this.parentRole();
    if (contact.parentContact && parentRole) {
      request = {
        ...request,
        counterparties: [
          ...request.counterparties,
          {
            contactID: contact.parentContact.id,
            role: parentRole,
          },
        ],
      };
    }
    this.orderService.setOrderCounterparties(request).subscribe({
      next: (counterparty) => {
        console.log(
          'onContactChanged(): setOrderCounterparties() =>',
          counterparty,
        );
        if (!this.order()?.brief) {
          return;
        }
      },
      error: this.errorLogger.logErrorHandler(
        `Failed to set order's counterparty`,
      ),
    });
  }

  private emitOrder(order: ILogistOrderContext): void {
    this.order.set(order);
  }
}
