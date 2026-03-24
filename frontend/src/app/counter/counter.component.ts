import { Component, OnInit, ChangeDetectorRef } from '@angular/core';
import { CommonModule } from '@angular/common';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { FormsModule } from '@angular/forms';

interface CountData {
  buckets: number;
  strawberries: number;
  strawberriesPerBucket: number;
  totalStrawberries: number;
}

@Component({
  selector: 'app-counter',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './counter.component.html',
  styleUrls: ['./counter.component.css']
})
export class CounterComponent implements OnInit {
  buckets: number = 0;
  strawberries: number = 0;
  strawberriesPerBucket: number = 50;
  totalStrawberries: number = 0;
  password: string = '';
  showPasswordInput: boolean = false;
  errorMessage: string = '';
  successMessage: string = '';

  private apiUrl = '/api/strawberry-counter';

  constructor(private http: HttpClient, private cdr: ChangeDetectorRef) {}

  ngOnInit() {
    this.loadCount();
    setInterval(() => this.loadCount(), 5000);
  }

  loadCount() {
    this.http.get<CountData>(`${this.apiUrl}/count`).subscribe({
      next: (data) => {
        this.buckets = data.buckets;
        this.strawberries = data.strawberries;
        this.strawberriesPerBucket = data.strawberriesPerBucket;
        this.totalStrawberries = data.totalStrawberries;
      },
      error: (error) => {
        console.error('Error loading count:', error);
      }
    });
  }

  togglePasswordInput() {
    this.showPasswordInput = !this.showPasswordInput;
    this.errorMessage = '';
    this.successMessage = '';
  }

  updateCount(action: string, amount: number) {
    if (!this.password) {
      this.errorMessage = 'Please enter password';
      return;
    }

    const headers = new HttpHeaders({
      'Authorization': `Bearer ${this.password}`,
      'Content-Type': 'application/json'
    });

    this.http.post<CountData>(`${this.apiUrl}/count/update`,
      { action, amount },
      { headers }
    ).subscribe({
      next: (data) => {
        this.buckets = data.buckets;
        this.strawberries = data.strawberries;
        this.strawberriesPerBucket = data.strawberriesPerBucket;
        this.totalStrawberries = data.totalStrawberries;
        this.errorMessage = '';
        this.successMessage = 'Updated successfully!';
        this.cdr.detectChanges();
        setTimeout(() => {
          this.successMessage = '';
          this.cdr.detectChanges();
        }, 2000);
      },
      error: (error) => {
        this.errorMessage = 'Invalid password or error updating';
        this.successMessage = '';
        this.cdr.detectChanges();
      }
    });
  }

  getStrawberryEmojis(): string[] {
    return Array(this.totalStrawberries).fill('🍓');
  }
}
