'use client';

import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Button } from '@/components/ui/button';
import { Image, Upload, X } from 'lucide-react';

interface ImageFieldProps {
  label: string;
  value: string;
  onChange: (value: string) => void;
}

export function ImageField({ label, value, onChange }: ImageFieldProps) {
  return (
    <div className="space-y-2">
      <Label className="text-xs font-medium">{label}</Label>

      {value ? (
        <div className="relative group">
          <img
            src={value}
            alt={label}
            className="w-full h-32 object-cover rounded-md border"
          />
          <div className="absolute inset-0 bg-black/50 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center gap-2">
            <Button
              variant="secondary"
              size="sm"
              onClick={() => {
                const url = prompt('Enter image URL:', value);
                if (url) onChange(url);
              }}
            >
              <Upload className="h-3 w-3 mr-1" />
              Change
            </Button>
            <Button
              variant="destructive"
              size="sm"
              onClick={() => onChange('')}
            >
              <X className="h-3 w-3 mr-1" />
              Remove
            </Button>
          </div>
        </div>
      ) : (
        <Button
          variant="outline"
          className="w-full h-32"
          onClick={() => {
            const url = prompt('Enter image URL:');
            if (url) onChange(url);
          }}
        >
          <div className="flex flex-col items-center gap-2 text-muted-foreground">
            <Image className="h-8 w-8" />
            <span className="text-xs">Add Image</span>
          </div>
        </Button>
      )}

      <Input
        value={value || ''}
        onChange={(e) => onChange(e.target.value)}
        placeholder="https://example.com/image.jpg"
        className="h-8 text-sm"
      />
    </div>
  );
}
