**Best Practices**:

1. **Naming Convention**: Use timestamp or sequential numbers for migration files:
   ```
   000001_init.up.sql
   000001_init.down.sql
   000002_add_user_email.up.sql
   000002_add_user_email.down.sql
   ```

2. **Version Control**: Always commit migration files to your repository

3. **CI/CD Integration**: Run migrations as part of your deployment pipeline:
   ```bash
   # Example deployment script
   go run migrations/migrate.go -action up
   ./your-main-application
   ```

4. **Testing**: Test migrations in a staging environment before production

5. **Backup**: Always backup your database before running migrations in production

This setup provides a clean, maintainable, and production-ready migration system that's separate from your main application but still part of your project codebase.