'use client';

import { useEditorStore, PreviewMode } from '@/stores/editor-store';
import { cn } from '@/lib/utils';

interface DeviceFrameProps {
  children: React.ReactNode;
}

const deviceSizes: Record<PreviewMode, { width: string; height: string }> = {
  desktop: { width: '100%', height: '100%' },
  tablet: { width: '768px', height: '1024px' },
  mobile: { width: '375px', height: '667px' },
};

export function DeviceFrame({ children }: DeviceFrameProps) {
  const { previewMode } = useEditorStore();
  const size = deviceSizes[previewMode];

  return (
    <div className="flex items-start justify-center min-h-full p-8 overflow-auto">
      <div
        className={cn(
          'bg-background shadow-lg transition-all duration-300',
          previewMode === 'desktop' ? 'w-full' : 'border rounded-lg'
        )}
        style={{
          maxWidth: size.width,
          minHeight: previewMode === 'desktop' ? '100%' : size.height,
        }}
      >
        <div className="w-full h-full">{children}</div>
      </div>
    </div>
  );
}
