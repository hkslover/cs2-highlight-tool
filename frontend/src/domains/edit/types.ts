import type { ProduceHistoryItem } from "@/shared/types";

export type EditTransitionMode = "none" | "fade";

export interface EditSequenceItem {
  id: string;
  historyItem: ProduceHistoryItem;
  videoPath: string;
  duration: number;
}

export interface EditConcatClipPayload {
  video_path: string;
  duration: number;
  start_seconds?: number;
  end_seconds?: number;
}

export interface EditConcatTransitionPayload {
  type: "fade";
  duration: number;
  after_index: number;
}

export interface EditConcatRequestPayload {
  clips: EditConcatClipPayload[];
  transitions: EditConcatTransitionPayload[];
  export_preset?: string;
  vertical_fit?: string;
}

export type {
  EditExportPlatform,
  EditExportPresetId,
  EditExportPresetMeta,
  EditVerticalFitMode,
} from "./exportPresets";
