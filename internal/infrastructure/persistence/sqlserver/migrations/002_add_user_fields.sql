USE maskansso;
GO

-- Add new required fields
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'birth_date')
BEGIN
    ALTER TABLE [dbo].[users] ADD [birth_date] DATETIME2 NOT NULL DEFAULT GETUTCDATE();
END
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'mobile_number')
BEGIN
    ALTER TABLE [dbo].[users] ADD [mobile_number] NVARCHAR(20) NOT NULL DEFAULT '';
    CREATE INDEX IX_users_mobile_number ON [dbo].[users]([mobile_number]);
END
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'national_identity_code')
BEGIN
    ALTER TABLE [dbo].[users] ADD [national_identity_code] NVARCHAR(20) NOT NULL DEFAULT '';
    CREATE INDEX IX_users_national_identity_code ON [dbo].[users]([national_identity_code]);
END
GO

-- Remove unique constraint on email (if exists) to allow nullable email
-- Try to drop common constraint names
IF EXISTS (SELECT * FROM sys.key_constraints WHERE parent_object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'UQ__users__email')
BEGIN
    ALTER TABLE [dbo].[users] DROP CONSTRAINT UQ__users__email;
END
GO

-- Try alternative constraint name pattern
IF EXISTS (SELECT * FROM sys.key_constraints WHERE parent_object_id = OBJECT_ID(N'[dbo].[users]') AND name LIKE 'UQ__users__%email%')
BEGIN
    DECLARE @constraintName NVARCHAR(200);
    SELECT TOP 1 @constraintName = name 
    FROM sys.key_constraints 
    WHERE parent_object_id = OBJECT_ID(N'[dbo].[users]') 
      AND type = 'UQ'
      AND name LIKE 'UQ__users__%email%';
    
    IF @constraintName IS NOT NULL
    BEGIN
        DECLARE @sql NVARCHAR(MAX) = 'ALTER TABLE [dbo].[users] DROP CONSTRAINT [' + @constraintName + ']';
        EXEC sp_executesql @sql;
    END
END
GO

-- Drop email index if exists
IF EXISTS (SELECT * FROM sys.indexes WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'IX_users_email')
BEGIN
    DROP INDEX IX_users_email ON [dbo].[users];
END
GO

-- Make email nullable
IF EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'email' AND is_nullable = 0)
BEGIN
    ALTER TABLE [dbo].[users] ALTER COLUMN [email] NVARCHAR(255) NULL;
    CREATE INDEX IX_users_email ON [dbo].[users]([email]);
END
GO

-- Make password_hash nullable
IF EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'password_hash' AND is_nullable = 0)
BEGIN
    ALTER TABLE [dbo].[users] ALTER COLUMN [password_hash] NVARCHAR(500) NULL;
END
GO

-- Add optional personal info fields
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'first_name')
BEGIN
    ALTER TABLE [dbo].[users] ADD [first_name] NVARCHAR(100) NULL;
END
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'last_name')
BEGIN
    ALTER TABLE [dbo].[users] ADD [last_name] NVARCHAR(100) NULL;
END
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'father_name')
BEGIN
    ALTER TABLE [dbo].[users] ADD [father_name] NVARCHAR(100) NULL;
END
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'gender')
BEGIN
    ALTER TABLE [dbo].[users] ADD [gender] NVARCHAR(20) NULL;
END
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'death_status')
BEGIN
    ALTER TABLE [dbo].[users] ADD [death_status] NVARCHAR(50) NULL;
END
GO

-- Add optional ID fields
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'id_serie')
BEGIN
    ALTER TABLE [dbo].[users] ADD [id_serie] NVARCHAR(50) NULL;
END
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'id_serial')
BEGIN
    ALTER TABLE [dbo].[users] ADD [id_serial] NVARCHAR(50) NULL;
END
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'certificate_number')
BEGIN
    ALTER TABLE [dbo].[users] ADD [certificate_number] NVARCHAR(50) NULL;
END
GO

-- Add status fields
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'phone_number_confirmed')
BEGIN
    ALTER TABLE [dbo].[users] ADD [phone_number_confirmed] BIT NOT NULL DEFAULT 0;
END
GO

-- Add verification fields
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'shahkar_verification')
BEGIN
    ALTER TABLE [dbo].[users] ADD [shahkar_verification] BIT NOT NULL DEFAULT 0;
END
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND name = 'nid_verification')
BEGIN
    ALTER TABLE [dbo].[users] ADD [nid_verification] BIT NOT NULL DEFAULT 0;
END
GO

