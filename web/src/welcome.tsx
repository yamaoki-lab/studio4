import { Text } from '@react-spectrum/s2'
import { style } from '@react-spectrum/s2/style' with { type: 'macro' }
import { defineAppStart } from 'silica'

export default defineAppStart(({ openWindow }) => {
  openWindow({
    title: 'Studio4',
    content: (
      <div className={style({ padding: 16, font: 'body' })}>
        <Text>YAMAOKI STUDIO Ver.4</Text>
      </div>
    ),
  })
  return { open: null, shouldTerminateAfterLastWindowClosed: null, cleanup: null }
})
