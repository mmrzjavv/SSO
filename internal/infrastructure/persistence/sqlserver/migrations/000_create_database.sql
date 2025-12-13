-- Create database if it doesn't exist
IF NOT EXISTS (SELECT * FROM sys.databases WHERE name = 'maskansso')
BEGIN
    CREATE DATABASE maskansso;
END
GO

USE maskansso;
GO


