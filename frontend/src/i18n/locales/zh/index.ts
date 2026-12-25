import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import landing from './landing'
import common from './common'
import dashboard from './dashboard'
import channelMonitorV2 from './channelMonitorV2'
import batchImage from './batchImage'
import admin from './admin'
import misc from './misc'
import shell from './shell'
import adminConsole from './adminConsole'
import userConsole from './userConsole'
import docsAgent from './docsAgent'
import publicUi from './publicUi'

export default {
  adminAccessKeys,
  mcp,
  ...landing,
  ...common,
  ...dashboard,
  ...channelMonitorV2,
  ...batchImage,
  admin,
  ...misc,
  shell,
  adminConsole,
  userConsole,
  docsAgent,
  publicUi,
}
