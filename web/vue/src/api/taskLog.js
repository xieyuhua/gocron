/*
 * @Author: "xieyuhua" "1130
 * @Date: 2026-03-05 17:48:34
 * @LastEditors: "xieyuhua" "1130
 * @LastEditTime: 2026-03-06 08:35:39
 * @FilePath: \vue\src\api\taskLog.js
 * @Description: 这是默认设置,请设置`customMade`, 打开koroFileHeader查看配置 进行设置: https://github.com/OBKoro1/koro1FileHeader/wiki/%E9%85%8D%E7%BD%AE
 */
import httpClient from '../utils/httpClient'

export default {
  // list (query, callback) {
  //   httpClient.get('/task/log', query, callback)
  // },
  list (query, callback) {
    httpClient.batchGet([
      {
        uri: '/task/log',
        params: query
      },
      {
        uri: '/task/log/table'
      }
    ], callback)
  },
  clear (callback) {
    httpClient.post('/task/log/clear', {}, callback)
  },

  stop (id, taskId, callback) {
    httpClient.post('/task/log/stop', {id, task_id: taskId}, callback)
  }
}
