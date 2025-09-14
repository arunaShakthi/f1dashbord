"""
Configuration settings for the FastF1 data extraction service.
"""

import os
from typing import Optional

class Config:
    """Base configuration class"""
    
    # FastF1 settings
    FASTF1_CACHE_DIR: str = os.getenv('FASTF1_CACHE_DIR', './cache')
    FASTF1_CACHE_DISABLED: bool = os.getenv('FASTF1_CACHE_DISABLED', 'false').lower() == 'true'
    
    # Redis settings
    REDIS_URL: str = os.getenv('REDIS_URL', 'redis://localhost:6379')
    REDIS_HOST: str = os.getenv('REDIS_HOST', 'localhost')
    REDIS_PORT: int = int(os.getenv('REDIS_PORT', '6379'))
    REDIS_PASSWORD: Optional[str] = os.getenv('REDIS_PASSWORD')
    REDIS_DB: int = int(os.getenv('REDIS_DB', '0'))
    
    # Rate limiting settings
    RATE_LIMIT_MAX_REQUESTS: int = int(os.getenv('RATE_LIMIT_MAX_REQUESTS', '10'))
    RATE_LIMIT_TIME_WINDOW: int = int(os.getenv('RATE_LIMIT_TIME_WINDOW', '60'))
    
    # Cache TTL settings (in seconds)
    CACHE_TTL_RACES: int = int(os.getenv('CACHE_TTL_RACES', '3600'))  # 1 hour
    CACHE_TTL_RACE_DATA: int = int(os.getenv('CACHE_TTL_RACE_DATA', '1800'))  # 30 minutes
    CACHE_TTL_DRIVERS: int = int(os.getenv('CACHE_TTL_DRIVERS', '900'))  # 15 minutes
    CACHE_TTL_CONSTRUCTORS: int = int(os.getenv('CACHE_TTL_CONSTRUCTORS', '900'))  # 15 minutes
    CACHE_TTL_LAP_TIMES: int = int(os.getenv('CACHE_TTL_LAP_TIMES', '600'))  # 10 minutes
    CACHE_TTL_TELEMETRY: int = int(os.getenv('CACHE_TTL_TELEMETRY', '300'))  # 5 minutes
    
    # API settings
    API_HOST: str = os.getenv('API_HOST', '0.0.0.0')
    API_PORT: int = int(os.getenv('API_PORT', '5000'))
    API_DEBUG: bool = os.getenv('FLASK_ENV') == 'development'
    
    # Data extraction settings
    MAX_HISTORICAL_YEARS: int = int(os.getenv('MAX_HISTORICAL_YEARS', '5'))
    DEFAULT_YEAR: int = int(os.getenv('DEFAULT_YEAR', '2024'))
    DEFAULT_SESSION_TYPE: str = os.getenv('DEFAULT_SESSION_TYPE', 'R')
    
    # Logging settings
    LOG_LEVEL: str = os.getenv('LOG_LEVEL', 'INFO')
    LOG_FORMAT: str = os.getenv('LOG_FORMAT', '%(asctime)s - %(name)s - %(levelname)s - %(message)s')
    
    # Error handling settings
    MAX_RETRIES: int = int(os.getenv('MAX_RETRIES', '3'))
    RETRY_DELAY: int = int(os.getenv('RETRY_DELAY', '1'))  # seconds
    
    # Performance settings
    BATCH_SIZE: int = int(os.getenv('BATCH_SIZE', '100'))
    MAX_CONCURRENT_REQUESTS: int = int(os.getenv('MAX_CONCURRENT_REQUESTS', '5'))


class DevelopmentConfig(Config):
    """Development configuration"""
    API_DEBUG = True
    LOG_LEVEL = 'DEBUG'
    RATE_LIMIT_MAX_REQUESTS = 20  # More lenient for development


class ProductionConfig(Config):
    """Production configuration"""
    API_DEBUG = False
    LOG_LEVEL = 'WARNING'
    RATE_LIMIT_MAX_REQUESTS = 5  # More restrictive for production


class TestingConfig(Config):
    """Testing configuration"""
    API_DEBUG = True
    LOG_LEVEL = 'DEBUG'
    FASTF1_CACHE_DISABLED = True
    REDIS_DB = 1  # Use different Redis DB for testing


def get_config() -> Config:
    """Get configuration based on environment"""
    env = os.getenv('FLASK_ENV', 'development').lower()
    
    if env == 'production':
        return ProductionConfig()
    elif env == 'testing':
        return TestingConfig()
    else:
        return DevelopmentConfig()
