"use client";

import { SchemaSetting } from "@/stores/editor-store";
import { TextField } from "./field-renderers/text-field";
import { ColorField } from "./field-renderers/color-field";
import { ImageField } from "./field-renderers/image-field";
import { SelectField } from "./field-renderers/select-field";
import { RangeField } from "./field-renderers/range-field";
import { TextAreaField } from "./field-renderers/textarea-field";
import { UrlField } from "./field-renderers/url-field";

interface SchemaFormProps {
  schema: SchemaSetting[];
  values: Record<string, any>;
  onChange: (values: Record<string, any>) => void;
}

export function SchemaForm({ schema, values, onChange }: SchemaFormProps) {
  const handleFieldChange = (fieldId: string, value: any) => {
    onChange({ ...values, [fieldId]: value });
  };

  return (
    <div className="space-y-4">
      {schema.map((field) => {
        const value = values[field.id] ?? field.default;

        switch (field.type) {
          case "text":
            return (
              <TextField
                key={field.id}
                label={field.label}
                value={value}
                onChange={(val: string) => handleFieldChange(field.id, val)}
              />
            );

          case "textarea":
            return (
              <TextAreaField
                key={field.id}
                label={field.label}
                value={value}
                onChange={(val) => handleFieldChange(field.id, val)}
              />
            );

          case "color":
            return (
              <ColorField
                key={field.id}
                label={field.label}
                value={value}
                onChange={(val) => handleFieldChange(field.id, val)}
              />
            );

          case "image":
            return (
              <ImageField
                key={field.id}
                label={field.label}
                value={value}
                onChange={(val) => handleFieldChange(field.id, val)}
              />
            );

          case "select":
            return (
              <SelectField
                key={field.id}
                label={field.label}
                value={value}
                options={field.options || []}
                onChange={(val) => handleFieldChange(field.id, val)}
              />
            );

          case "range":
            return (
              <RangeField
                key={field.id}
                label={field.label}
                value={value}
                min={field.min ?? 0}
                max={field.max ?? 100}
                step={field.step ?? 1}
                unit={field.unit}
                onChange={(val) => handleFieldChange(field.id, val)}
              />
            );

          case "url":
            return (
              <UrlField
                key={field.id}
                label={field.label}
                value={value}
                onChange={(val) => handleFieldChange(field.id, val)}
              />
            );

          default:
            return null;
        }
      })}
    </div>
  );
}
