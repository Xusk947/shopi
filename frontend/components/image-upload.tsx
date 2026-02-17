"use client"

import { useState, useRef } from "react"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { Upload, X, Loader2, Image as ImageIcon } from "lucide-react"
import { toast } from "sonner"
import Client, { Local } from "@/lib/client"
import type { media } from "@/lib/client"

type MediaFile = media.MediaFile

interface ImageUploadProps {
  shopId: string
  token: string
  onUploadComplete: (media: MediaFile) => void
  maxSizeMB?: number
}

export function ImageUpload({ shopId, token, onUploadComplete, maxSizeMB = 20 }: ImageUploadProps) {
  const [uploading, setUploading] = useState(false)
  const [progress, setProgress] = useState(0)
  const fileInputRef = useRef<HTMLInputElement>(null)

  const encoreClient = new Client(Local, { auth: token })

  const handleFileSelect = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = Array.from(e.target.files ?? [])
    if (files.length === 0) return

    const maxSize = maxSizeMB * 1024 * 1024
    const validFiles: File[] = []
    for (const file of files) {
      if (!file.type.startsWith('image/')) {
        toast.error(`"${file.name}" is not an image`)
        continue
      }
      if (file.size > maxSize) {
        toast.error(`"${file.name}" exceeds ${maxSizeMB}MB`)
        continue
      }
      validFiles.push(file)
    }
    if (validFiles.length === 0) return

    await uploadFiles(validFiles)
    e.target.value = ''
  }

  const uploadFiles = async (files: File[]) => {
    setUploading(true)
    const total = files.length
    let done = 0

    for (const file of files) {
      try {
        setProgress(Math.round((done / total) * 100))
        const uploadUrlResponse = await encoreClient.media.CreateUploadURL({
          shop_id: shopId,
          filename: file.name,
          mime_type: file.type,
          file_size: file.size
        })

        const uploadResponse = await fetch(uploadUrlResponse.upload_url, {
          method: 'PUT',
          body: file,
          headers: { 'Content-Type': file.type }
        })
        if (!uploadResponse.ok) throw new Error('Failed to upload file to storage')

        const completeResponse = await encoreClient.media.CompleteUpload({
          session_id: uploadUrlResponse.session_id,
          alt_text: file.name,
          original_filename: file.name
        })

        done += 1
        setProgress(Math.round((done / total) * 100))
        onUploadComplete(completeResponse.media)
      } catch (error) {
        console.error('Upload error:', error)
        toast.error(`Failed to upload "${file.name}"`)
      }
    }

    setUploading(false)
    setProgress(0)
    if (done > 0) {
      toast.success(done === total ? `${done} image(s) uploaded` : `${done}/${total} image(s) uploaded`)
    }
  }

  const handleClick = () => {
    fileInputRef.current?.click()
  }

  return (
    <div>
      <input
        ref={fileInputRef}
        type="file"
        accept="image/*"
        multiple
        onChange={handleFileSelect}
        className="hidden"
      />

      <Button
        type="button"
        variant="outline"
        onClick={handleClick}
        disabled={uploading}
        className="w-full"
      >
        {uploading ? (
          <>
            <Loader2 className="h-4 w-4 mr-2 animate-spin" />
            Uploading {progress}%
          </>
        ) : (
          <>
            <Upload className="h-4 w-4 mr-2" />
            Upload image(s)
          </>
        )}
      </Button>
    </div>
  )
}

import { DndContext, closestCenter, KeyboardSensor, PointerSensor, useSensor, useSensors, DragEndEvent } from '@dnd-kit/core';
import { arrayMove, SortableContext, sortableKeyboardCoordinates, useSortable, rectSortingStrategy } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';

interface SortableImageProps {
  image: MediaFile;
  onRemove: (mediaId: string) => void;
  cdnBaseUrl?: string;
}

function SortableImage({ image, onRemove, cdnBaseUrl }: SortableImageProps) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: image.id });

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
    zIndex: isDragging ? 10 : 1,
    opacity: isDragging ? 0.5 : 1,
  };

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners}>
      <Card className="relative group overflow-hidden h-full">
        <div className="aspect-square relative">
          <img
            src={image.url || `${cdnBaseUrl || ''}/cdn/${image.id}`}
            alt={image.alt_text || image.original_filename}
            className="w-full h-full object-cover pointer-events-none" // prevent browser image drag
          />
          <div className="absolute inset-0 bg-black/50 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center">
            <Button
              variant="destructive"
              size="icon"
              className="pointer-events-auto" // re-enable clicks for button
              onPointerDown={(e) => e.stopPropagation()} // prevent drag start on button click
              onClick={(e) => {
                e.preventDefault();
                onRemove(image.id);
              }}
            >
              <X className="h-4 w-4" />
            </Button>
          </div>
        </div>
        <div className="p-2">
          <p className="text-xs text-muted-foreground truncate">
            {image.original_filename}
          </p>
          {image.width && image.height && (
            <p className="text-xs text-muted-foreground">
              {image.width} × {image.height}
            </p>
          )}
        </div>
      </Card>
    </div>
  );
}

interface ImageGalleryProps {
  images: MediaFile[]
  onRemove: (mediaId: string) => void
  onReorder?: (images: MediaFile[]) => void
  cdnBaseUrl?: string
}

export function ImageGallery({ images, onRemove, onReorder, cdnBaseUrl }: ImageGalleryProps) {
  const sensors = useSensors(
    useSensor(PointerSensor),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
    })
  );

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event;

    if (over && active.id !== over.id && onReorder) {
      const oldIndex = images.findIndex((img) => img.id === active.id);
      const newIndex = images.findIndex((img) => img.id === over.id);

      onReorder(arrayMove(images, oldIndex, newIndex));
    }
  };

  if (images.length === 0) {
    return (
      <Card className="p-8 text-center border-dashed">
        <ImageIcon className="h-12 w-12 mx-auto text-muted-foreground mb-2" />
        <p className="text-sm text-muted-foreground">No images uploaded yet</p>
      </Card>
    )
  }

  if (!onReorder) {
    return (
      <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
        {images.map((image) => (
          <Card key={image.id} className="relative group overflow-hidden">
            <div className="aspect-square relative">
              <img
                src={image.url || `${cdnBaseUrl || ''}/cdn/${image.id}`}
                alt={image.alt_text || image.original_filename}
                className="w-full h-full object-cover"
              />
              <div className="absolute inset-0 bg-black/50 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center">
                <Button
                  variant="destructive"
                  size="icon"
                  onClick={() => onRemove(image.id)}
                >
                  <X className="h-4 w-4" />
                </Button>
              </div>
            </div>
            <div className="p-2">
              <p className="text-xs text-muted-foreground truncate">
                {image.original_filename}
              </p>
              {image.width && image.height && (
                <p className="text-xs text-muted-foreground">
                  {image.width} × {image.height}
                </p>
              )}
            </div>
          </Card>
        ))}
      </div>
    )
  }

  return (
    <DndContext
      sensors={sensors}
      collisionDetection={closestCenter}
      onDragEnd={handleDragEnd}
    >
      <SortableContext
        items={images.map(img => img.id)}
        strategy={rectSortingStrategy}
      >
        <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
          {images.map((image) => (
            <SortableImage
              key={image.id}
              image={image}
              onRemove={onRemove}
              cdnBaseUrl={cdnBaseUrl}
            />
          ))}
        </div>
      </SortableContext>
    </DndContext>
  )
}
