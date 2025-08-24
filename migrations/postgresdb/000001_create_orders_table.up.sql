-- Create Orders table
CREATE TABLE Orders (
    OrderID VARCHAR(37) PRIMARY KEY,
    UserId VARCHAR(37) NOT NULL,
    OrderStatus VARCHAR(50) NOT NULL,
    IsFinal BOOLEAN NOT NULL,
    CreateAt TIMESTAMP NOT NULL,
    UpdateAt TIMESTAMP NOT NULL
);