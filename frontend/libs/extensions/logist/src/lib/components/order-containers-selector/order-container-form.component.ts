import { UpperCasePipe } from '@angular/common';
import { Component, EventEmitter, Output, model } from '@angular/core';
import {
  IonCheckbox,
  IonCol,
  IonGrid,
  IonInput,
  IonItem,
  IonLabel,
  IonRow,
} from '@ionic/angular';
import { ShippingPointTask } from '../../dto';
import { IContainer } from './condainer-interface';

@Component({
  selector: 'sneat-order-container-form',
  templateUrl: 'order-container-form.component.html',
  imports: [
    IonGrid,
    IonRow,
    IonCol,
    IonItem,
    IonLabel,
    IonInput,
    IonCheckbox,
    UpperCasePipe,
  ],
})
export class OrderContainerFormComponent {
  readonly container = model<IContainer>({ id: '', type: 'unknown' });

  @Output() readonly toggled = new EventEmitter<IContainer>();

  get load(): boolean {
    return this.container()?.tasks?.includes('load') || false;
  }

  get unload(): boolean {
    return this.container()?.tasks?.includes('load') || false;
  }

  onTaskCheckChanged(event: Event, task: ShippingPointTask): void {
    const { checked } = (event as CustomEvent).detail;
    const container = this.container();
    if (checked && !container.tasks?.includes(task)) {
      this.container.set({
        ...container,
        tasks: [...(container.tasks || []), task],
      });
    } else if (!checked && container.tasks?.includes(task)) {
      this.container.set({
        ...container,
        tasks: container.tasks?.filter((t) => t !== task),
      });
    }
    const updatedContainer = {
      ...this.container(),
      checked: !!this.container().tasks?.length,
    };
    this.container.set(updatedContainer);
    this.toggled.emit(updatedContainer);
  }
}
