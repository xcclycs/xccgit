# API更新规则

## 自动更新API

### Swagger文档维护

创建新的API路由或修改现有的API路由时,必须更新和/或创建Swagger文档。这些文档使用go-swagger注释生成。

#### 规范说明

- Swagger注释的结构遵循go-swagger规范
- 更多信息请参考:
  - [Swagger 2.0文档](https://swagger.io/specification/v2/)
  - 参考先前添加新API端点的PR,例如PR #5483

#### API兼容性注意事项

**重要**: 不要破坏下游用户依赖的API。

在稳定的API上:
- ✅ 添加新字段/端点是可以接受的
- ❌ 删除字段/端点将会被拒绝
- ❌ 对API进行根本性更改将会被拒绝

#### Swagger文档生成流程

创建或更改API端点后,执行以下步骤:

1. **重新生成Swagger文档**
   ```bash
   make generate-swagger
   ```

2. **验证生成的Swagger文件并拼写检查**
   ```bash
   make swagger-validate misspell-check
   ```

3. **提交更改**
   - 必须提交更改后的swagger JSON文件
   - 持续集成服务器会检查是否已完成此步骤:
     ```bash
     make swagger-check
     ```

#### 相关Makefile命令

- `make generate-swagger` - 从代码注释生成swagger规范
- `make swagger-check` - 检查swagger规范是否需要重新生成
- `make swagger-validate` - 验证swagger规范是否有效
- `make generate-openapi3` - 从Swagger 2.0规范生成OpenAPI 3.0规范
- `make openapi3-check` - 检查OpenAPI 3.0规范是否需要重新生成

#### Swagger文件位置

- Swagger 2.0规范: `templates/swagger/v1_json.tmpl`
- Swagger输入: `templates/swagger/v1_input.json`
- OpenAPI 3.0规范: `templates/swagger/v1_openapi3_json.tmpl`

#### 最佳实践

1. 在添加新API端点时,始终添加完整的Swagger注释
2. 包括所有参数、响应和错误代码的文档
3. 使用有意义的描述和示例
4. 确保所有必需字段都有适当的标记
5. 测试API文档在Swagger UI中正确显示
