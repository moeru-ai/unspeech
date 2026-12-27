import type { SpeechModel } from '@xsai/audio'

export interface SpeechProviderWithExtraOptions<TModel extends string = string, TExtra = undefined> {
  speech: (model: TModel, options?: TExtra) => SpeechModel
}
