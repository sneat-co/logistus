import { AfterViewInit, Component, inject, ViewChild } from '@angular/core';
import { IonApp } from '@ionic/angular/ion-app';
import { IonContent } from '@ionic/angular/ion-content';
import { IonHeader } from '@ionic/angular/ion-header';
import { IonIcon } from '@ionic/angular/ion-icon';
import { IonMenu } from '@ionic/angular/ion-menu';
import { IonRouterOutlet } from '@ionic/angular/ion-router-outlet';
import { IonSplitPane } from '@ionic/angular/ion-split-pane';
import { IonText } from '@ionic/angular/ion-text';
import { IonTitle } from '@ionic/angular/ion-title';
import { IonToolbar } from '@ionic/angular/ion-toolbar';
import { SneatBaseAppComponent } from '@sneat/app';
import { TopMenuService } from '@sneat/core';

@Component({
  selector: 'sneat-root',
  templateUrl: './logist-app.component.html',
  imports: [
    IonApp,
    IonSplitPane,
    IonMenu,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonIcon,
    IonText,
    IonContent,
    IonRouterOutlet,
  ],
})
export class LogistAppComponent
  extends SneatBaseAppComponent
  implements AfterViewInit
{
  @ViewChild('ionSplitPane') ionSplitPane!: IonSplitPane;

  constructor() {
    const topMenuService = inject(TopMenuService);

    super(topMenuService);
    // window.addEventListener('hashchange', (event: HashChangeEvent) => {
    // 	// Log the state data to the console
    // 	console.log('hashchange', event.newURL);
    // 	this.ionSplitPane.disabled = location.hash === '#print';
    // });
  }

  ngAfterViewInit(): void /* Intentionally not ngOnInit */ {
    if (this.ionSplitPane) {
      if (location.hash === '#print') {
        this.ionSplitPane.disabled = true;
      }
    }
  }
}
